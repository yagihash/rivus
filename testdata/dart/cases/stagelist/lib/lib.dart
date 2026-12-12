// A Pipe that holds a list of Stages (a closure of String -> String) in a field and applies each one in `run`: the source is
// captured by a stage that is made in the caller (`markStage(source())`) and the sink reads what `run` returns. A function whose
// name ends in F has a flow; one that ends in C has none (the flow would be a false positive); one that ends in MissF has a flow
// that rivus does not find yet (KNOWN MISS), and the test (cmd/rivus/dart_stagelist_test.go) pins that it has no finding. The list
// is followed whichever way it is filled (a literal, a spread, `List.of`, `toList`, `List.unmodifiable`, `add`, `addAll`, a chain
// or a cascade of `add`) and whichever way it is walked (`for`, an index, `fold`, `forEach`, `map`). A closure that captured the
// source and is put in a list of the same function by a spread (`localSpreadF`) keeps what it captured.

typedef Stage = String Function(String);

String source() => 'tainted';
void sink(String s) {}

Stage markStage(String m) => (v) => v + m;
Stage cleanStage() => (v) => v;

class Pipe {
  final List<Stage> stages;
  Pipe(this.stages);

  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }

  String runIndexed(String input) {
    var x = input;
    for (var i = 0; i < stages.length; i++) {
      x = stages[i](x);
    }
    return x;
  }

  String runFirst(String input) => stages[0](input);
}

// the whole shape: a list of one stage in a field, the stage a closure that captured the source
void flowSingleF() {
  sink(Pipe([markStage(source())]).run('x'));
}

void flowSingleC() {
  sink(Pipe([cleanStage()]).run('x'));
}

// the list is built first, then given to the Pipe
void flowListVarF() {
  final l = <Stage>[markStage(source())];
  sink(Pipe(l).run('x'));
}

// the stage is a variable, the list is a literal of it
void flowStageVarF() {
  final s = markStage(source());
  sink(Pipe([s]).run('x'));
}

// the stage is an inline closure that captured the source
void flowInlineF() {
  final m = source();
  sink(Pipe([(v) => v + m]).run('x'));
}

// the stage list is read by an index, not by a loop
void flowIndexedF() {
  sink(Pipe([markStage(source())]).runIndexed('x'));
}

void flowFirstF() {
  sink(Pipe([markStage(source())]).runFirst('x'));
}

// without a Pipe: the same loop in the function that made the list
void flowLoopF() {
  final stages = <Stage>[markStage(source())];
  var x = 'x';
  for (final s in stages) {
    x = s(x);
  }
  sink(x);
}

// the list is a parameter of a function, not a field
String runAll(List<Stage> stages, String input) {
  var x = input;
  for (final s in stages) {
    x = s(x);
  }
  return x;
}

void flowParamF() {
  sink(runAll([markStage(source())], 'x'));
}

void flowParamC() {
  sink(runAll([cleanStage()], 'x'));
}

// the source is the input of run, not captured by a stage
void flowInputF() {
  sink(Pipe([cleanStage()]).run(source()));
}

// a stage that holds the source is an object of a class, not a closure
abstract class Step {
  String apply(String v);
}

class MarkStep implements Step {
  final String m;
  MarkStep(this.m);
  @override
  String apply(String v) => v + m;
}

class StepPipe {
  final List<Step> steps;
  StepPipe(this.steps);
  String run(String input) {
    var x = input;
    for (final s in steps) {
      x = s.apply(x);
    }
    return x;
  }
}

void flowStepObjectF() {
  sink(StepPipe([MarkStep(source())]).run('x'));
}

// a field that is not a list: the same stage
class OnePipe {
  final Stage stage;
  OnePipe(this.stage);
  String run(String input) => stage(input);
}

void flowOneStageF() {
  sink(OnePipe(markStage(source())).run('x'));
}

// Stage as a class with several implementations (a call of `apply` has more than one candidate): a Pipe of stages that holds
// the source in one of them
abstract class Stage2 {
  String apply(String v);
}

class UpperStage implements Stage2 {
  @override
  String apply(String v) => v.toUpperCase();
}

class TrimStage implements Stage2 {
  @override
  String apply(String v) => v.trim();
}

class MarkStage implements Stage2 {
  final String m;
  MarkStage(this.m);
  @override
  String apply(String v) => v + m;
}

Stage2 markStage2(String m) => MarkStage(m);

class Pipe2 {
  final List<Stage2> stages;
  Pipe2(this.stages);

  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s.apply(x);
    }
    return x;
  }

  String runFold(String input) => stages.fold(input, (x, s) => s.apply(x));
}

void flowManyImplsSingleF() {
  sink(Pipe2([markStage2(source())]).run('x'));
}

void flowManyImplsMixedF() {
  sink(Pipe2([UpperStage(), markStage2(source()), TrimStage()]).run('x'));
}

void flowManyImplsFoldF() {
  sink(Pipe2([markStage2(source())]).runFold('x'));
}

void flowManyImplsC() {
  sink(Pipe2([UpperStage(), TrimStage()]).run('x'));
}

void flowManyImplsInputF() {
  sink(Pipe2([UpperStage()]).run(source()));
}

// A stage that writes into the item it is given (the result of `run` is the item itself): what the source reaches is a field of
// the item, written by a closure that the list in the field holds
class Item {
  String tag = '';
  String other = '';
}

typedef Writer = void Function(Item);

Writer tagWriter(String m) => (it) {
      it.tag = m;
    };
Writer noopWriter() => (it) {};

class WPipe {
  final List<Writer> stages;
  WPipe(this.stages);

  Item run(Item it) {
    for (final s in stages) {
      s(it);
    }
    return it;
  }
}

void writerSingleF() {
  final it = Item();
  WPipe([tagWriter(source())]).run(it);
  sink(it.tag);
}

void writerResultF() {
  sink(WPipe([tagWriter(source())]).run(Item()).tag);
}

void writerOtherFieldC() {
  final it = Item();
  WPipe([tagWriter(source())]).run(it);
  sink(it.other);
}

void writerCleanC() {
  final it = Item();
  WPipe([noopWriter()]).run(it);
  sink(it.tag);
}

// without the Pipe
void writerLoopF() {
  final it = Item();
  final stages = <Writer>[tagWriter(source())];
  for (final s in stages) {
    s(it);
  }
  sink(it.tag);
}

void writerParamF() {
  final it = Item();
  applyAll([tagWriter(source())], it);
  sink(it.tag);
}

void applyAll(List<Writer> stages, Item it) {
  for (final s in stages) {
    s(it);
  }
}

// more ways to hold and to walk the list
class Pipe3 {
  final List<Stage> _stages;
  Pipe3(List<Stage> stages) : _stages = List.unmodifiable(stages);
  Pipe3.empty() : _stages = [];

  Pipe3 then(Stage s) => Pipe3([..._stages, s]);

  String run(String input) => _stages.fold(input, (x, s) => s(x));
  String runReduce(String input) => _stages.map((s) => s(input)).join(',');
  String runWhere(String input) {
    var x = input;
    _stages.forEach((s) => x = s(x));
    return x;
  }
}

void p3UnmodifiableF() {
  sink(Pipe3([markStage(source())]).run('x'));
}

void p3ThenF() {
  sink(Pipe3.empty().then(markStage(source())).run('x'));
}

void p3MapF() {
  sink(Pipe3([markStage(source())]).runReduce('x'));
}

void p3ForEachF() {
  sink(Pipe3([markStage(source())]).runWhere('x'));
}

class Pipe4 {
  final List<Stage> stages = [];
  Pipe4 add(Stage s) {
    stages.add(s);
    return this;
  }

  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

void p4AddF() {
  sink((Pipe4()..add(markStage(source()))).run('x'));
}

void p4AddChainF() {
  sink(Pipe4().add(markStage(source())).run('x'));
}

// the sink is not in the function of the source: the Pipe is built by a helper
Pipe buildPipe(String m) => Pipe([markStage(m)]);

void builtByHelperF() {
  sink(buildPipe(source()).run('x'));
}

// how the constructor keeps the list
class PipeOf {
  final List<Stage> stages;
  PipeOf(List<Stage> s) : stages = List.of(s);
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeToList {
  final List<Stage> stages;
  PipeToList(List<Stage> s) : stages = s.toList();
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeSpread {
  final List<Stage> stages;
  PipeSpread(List<Stage> s) : stages = [...s];
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeUnmod {
  final List<Stage> stages;
  PipeUnmod(List<Stage> s) : stages = List.unmodifiable(s);
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeAddAll {
  final List<Stage> stages = [];
  PipeAddAll(List<Stage> s) {
    stages.addAll(s);
  }
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeAdd {
  final List<Stage> stages = [];
  PipeAdd(Stage s) {
    stages.add(s);
  }
  String run(String input) {
    var x = input;
    for (final s in stages) {
      x = s(x);
    }
    return x;
  }
}

class PipeForEach {
  final List<Stage> stages;
  PipeForEach(this.stages);
  String run(String input) {
    var x = input;
    stages.forEach((s) {
      x = s(x);
    });
    return x;
  }
}

class PipeMap {
  final List<Stage> stages;
  PipeMap(this.stages);
  String run(String input) => stages.map((s) => s(input)).join(',');
}

void ctorOfF() => sink(PipeOf([markStage(source())]).run('x'));
void ctorToListF() => sink(PipeToList([markStage(source())]).run('x'));
void ctorSpreadF() => sink(PipeSpread([markStage(source())]).run('x'));
void ctorUnmodF() => sink(PipeUnmod([markStage(source())]).run('x'));
void ctorAddAllF() => sink(PipeAddAll([markStage(source())]).run('x'));
void ctorAddF() => sink(PipeAdd(markStage(source())).run('x'));
void runForEachF() => sink(PipeForEach([markStage(source())]).run('x'));
void runMapF() => sink(PipeMap([markStage(source())]).run('x'));

// the list is filled and walked in one function
void localAddF() {
  final l = <Stage>[];
  l.add(markStage(source()));
  var x = 'x';
  for (final s in l) {
    x = s(x);
  }
  sink(x);
}

// a spread is a call of addAll: what the model writes to the list is the closure, and what the closure captured is written below
// it as well
void localSpreadF() {
  final a = <Stage>[markStage(source())];
  final l = [...a];
  var x = 'x';
  for (final s in l) {
    x = s(x);
  }
  sink(x);
}

// `l.add(fn)` is stored at the element 0 whichever add it is (the extractor does not count the adds): a read at an index that
// is not 0 does not miss it (the element cell is read as any index of a list). The first stage is clean, the second holds the
// source.
void localAddSecondF() {
  final l = <Stage>[];
  l.add(cleanStage());
  l.add(markStage(source()));
  sink(l[1]('x'));
}

// the stages of the list that is copied are closures that hold nothing themselves and captured the source (or a constant):
// addAll writes what they captured below the list it fills
void localAddAllF() {
  final a = <Stage>[markStage(source())];
  final l = <Stage>[];
  l.addAll(a);
  var x = 'x';
  for (final s in l) {
    x = s(x);
  }
  sink(x);
}

void localAddAllC() {
  final a = <Stage>[markStage('constant')];
  final l = <Stage>[];
  l.addAll(a);
  var x = 'x';
  for (final s in l) {
    x = s(x);
  }
  sink(x);
}

void localAddAllCalledF() {
  final a = <Stage>[markStage(source())];
  final l = <Stage>[];
  l.addAll(a);
  sink(l[0]('x'));
}
