import 'dart:convert';
import 'dart:io';

import 'run.dart';

int _lane = -1;
int _sel = -1;
int _val = 0;
final Map<int, Object?> _sinks = {};

int source(int k) => (_lane == 0 && _sel == k) ? _val : 100 + k;

String sourceString(int k) => (_lane == 1 && _sel == k) ? 'src$_val' : 'c$k';

void sink(int j, int v) {
  _sinks[j] = v;
}

void sinkString(int j, String v) {
  _sinks[j] = v;
}

void main(List<String> args) {
  if (args.isEmpty) {
    run_int();
    run_string();
    return;
  }
  if (args.length != 2 || args[0] != '-flows') {
    stderr.writeln('usage: bench [-flows v1,v2,...]');
    exit(2);
  }
  final vals = args[1].split(',').map(int.parse).toList();
  final passes = <Object?>[];
  for (var lane = 0; lane < 2; lane++) {
    final count = lane == 0 ? intSources : stringSources;
    for (var k = 0; k < count; k++) {
      for (final v in vals) {
        _sinks.clear();
        _lane = lane;
        _sel = k;
        _val = v;
        if (lane == 0) {
          run_int();
        } else {
          run_string();
        }
        final ids = _sinks.keys.toList()..sort();
        passes.add({
          'lane': lane == 0 ? 'int' : 'string',
          'src': k,
          'val': v,
          'sinks': {for (final j in ids) '$j': _sinks[j]},
        });
      }
    }
  }
  print(jsonEncode(passes));
}
