// An object that holds a list in a field, kept in a field of another object: the fields of the list's elements stay
// apart when the holder is made and used. A function whose name ends in F has a finding, one that ends in C has none.
import 'lib.dart';

class Row {
  final String key;
  final String qty;
  Row(this.key, this.qty);
}

class DB {
  final List<Row> rows = [];
  void insert(Row r) {
    rows.add(r);
  }

  List<Row> scan() => rows;
}

class Repo {
  final DB db;
  Repo(this.db);

  // written and read in one method
  void sameC() {
    db.insert(Row(source(), 'q'));
    sink(db.scan().last.qty);
  }

  void sameF() {
    db.insert(Row(source(), 'q'));
    sink(db.scan().last.key);
  }

  void firstC() {
    db.insert(Row(source(), 'q'));
    sink(db.rows.first.qty);
  }

  void firstF() {
    db.insert(Row(source(), 'q'));
    sink(db.rows.first.key);
  }

  void indexF() {
    db.insert(Row(source(), 'q'));
    sink(db.rows[0].key);
  }

  void eachC() {
    db.insert(Row(source(), 'q'));
    for (final r in db.scan()) {
      sink(r.qty);
    }
  }

  void eachF() {
    db.insert(Row(source(), 'q'));
    for (final r in db.scan()) {
      sink(r.key);
    }
  }

  // written here, read by the caller
  void put(String v) {
    db.insert(Row(v, 'q'));
  }
}

void runSameC() {
  Repo(DB()).sameC();
}

void runSameF() {
  Repo(DB()).sameF();
}

void runFirstC() {
  Repo(DB()).firstC();
}

void runFirstF() {
  Repo(DB()).firstF();
}

void runIndexF() {
  Repo(DB()).indexF();
}

void runEachC() {
  Repo(DB()).eachC();
}

void runEachF() {
  Repo(DB()).eachF();
}

void acrossC() {
  final db = DB();
  Repo(db).put(source());
  sink(db.scan().last.qty);
}

void acrossF() {
  final db = DB();
  Repo(db).put(source());
  sink(db.scan().last.key);
}

// a holder that is made after the write
void laterC() {
  final db = DB();
  db.insert(Row(source(), 'q'));
  sink(Repo(db).db.rows.last.qty);
}

void laterF() {
  final db = DB();
  db.insert(Row(source(), 'q'));
  sink(Repo(db).db.rows.last.key);
}

// the whole list is read
void wholeF() {
  final db = DB();
  db.insert(Row(source(), 'q'));
  sink(Repo(db).db.rows.join());
}
