// The same condition on a map in not_when of one rule and in only_when of another: each function calls respond once,
// and the call is either of the rule "plain" (not_when) or of "css" (only_when), by what its name says.
String source() => '';

void respond(Map<String, String> headers, String body) {}

const cssHeaders = {'Content-Type': 'text/css; charset=utf-8'};

void literalMatch() {
  respond({'content-type': 'text/css'}, source());
}

void constMatch() {
  respond(cssHeaders, source());
}

void mapOther() {
  respond({'content-type': 'text/html'}, source());
}

void mapUndecided(Map<String, String> headers) {
  respond(headers, source());
}

void mapBranch(bool b) {
  respond(b ? {'content-type': 'text/css'} : {'content-type': 'text/html'}, source());
}
