package graphdb

import (
	"database/sql"
	"sort"

	"github.com/yagihash/rivus/internal/model"
)

func writeSinkRules(tx *sql.Tx, rules *model.Rules) error {
	if rules == nil {
		return nil
	}
	for sym, sinks := range rules.Sinks {
		for _, s := range sinks {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO sink_rules(symbol,category) VALUES(?,?)`, sym, s.Category); err != nil {
				return err
			}
		}
	}
	return nil
}

// SinkRuleCategories lists, sorted, the categories of the sink rules of a symbol that the file was written with.
func (d *DB) SinkRuleCategories(symbol string) ([]string, error) {
	rows, err := d.db.Query(`SELECT category FROM sink_rules WHERE symbol = ? ORDER BY category`, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	sort.Strings(out)
	return out, rows.Err()
}
