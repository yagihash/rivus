package graphdb

import (
	"fmt"

	"github.com/yagihash/rivus/internal/taint"
)

// The scopes of a model (finding_models.scope).
const (
	scopeFinding = "finding"
	scopeStep    = "step"
)

func (w *findingWriter) model(m *taint.ModelRef, finding, scope string, path, seq int) error {
	_, err := w.tx.Exec(`INSERT INTO finding_models(finding_id,scope,path,seq,symbol,role,origin,decided_at,model_version,rationale) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		finding, scope, path, seq, m.Symbol, m.Role, m.Origin, m.DecidedAt, m.ModelVersion, m.Rationale)
	return err
}

func (w *findingWriter) models(fd *taint.Finding) error {
	for i := range fd.Models {
		if err := w.model(&fd.Models[i], fd.ID, scopeFinding, 0, i); err != nil {
			return err
		}
	}
	for i, ss := range fd.SharedState {
		if _, err := w.tx.Exec(`INSERT INTO finding_shared_state(finding_id,seq,place_kind,place_name,path,writers_flow,writers_all,writers_test,readers) VALUES(?,?,?,?,?,?,?,?,?)`,
			fd.ID, i, ss.Place.Kind, ss.Place.Name, ss.Path, ss.Writers.Flow, ss.Writers.All, ss.Writers.Test, ss.Readers); err != nil {
			return err
		}
	}
	return nil
}

// readModels fills the models of the findings, and gives the models of the steps to the steps.
func (d *DB) readModels(byID map[string]*taint.Finding, steps map[stepKey]*stepNotes) error {
	rows, err := d.db.Query(`SELECT finding_id, scope, path, seq, symbol, role, origin, decided_at, model_version, rationale FROM finding_models ORDER BY finding_id, scope, path, seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, scope string
		var path, seq int
		var m taint.ModelRef
		if err := rows.Scan(&id, &scope, &path, &seq, &m.Symbol, &m.Role, &m.Origin, &m.DecidedAt, &m.ModelVersion, &m.Rationale); err != nil {
			return err
		}
		switch scope {
		case scopeFinding:
			byID[id].Models = append(byID[id].Models, m)
		case scopeStep:
			k := stepKey{id, path, seq}
			if steps[k] == nil {
				steps[k] = &stepNotes{}
			}
			steps[k].model = &m
		default:
			return fmt.Errorf("%s: a model is in the scope %q, which this rivus does not know", d.Path, scope)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	ss, err := d.db.Query(`SELECT finding_id, place_kind, place_name, path, writers_flow, writers_all, writers_test, readers FROM finding_shared_state ORDER BY finding_id, seq`)
	if err != nil {
		return err
	}
	defer ss.Close()
	for ss.Next() {
		var id string
		var s taint.SharedState
		if err := ss.Scan(&id, &s.Place.Kind, &s.Place.Name, &s.Path, &s.Writers.Flow, &s.Writers.All, &s.Writers.Test, &s.Readers); err != nil {
			return err
		}
		byID[id].SharedState = append(byID[id].SharedState, s)
	}
	return ss.Err()
}
