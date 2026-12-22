// Libraries that take a function that may be left out. The bodies say nothing: rules.yaml of the case does.

void send(String? m, {void Function(Object)? withScope}) {}

void sendAt(String m, [void Function(Object)? withScope]) {}

String map(String m, {String Function(String)? f}) => '';
