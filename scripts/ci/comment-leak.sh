#!/usr/bin/env bash
# Fails when a comment of the code names what belongs to how the work is run and not to the code: a goal's number (G and 1-2 digits, with or
# without a dash), a cage task's number (five digits that start with 00), a work item number (DART-, RUST- or CORE- and digits), a heading numbered `--- #n` or `#n:` (also in a `///` or `//!` doc comment), or the person who decided something, with the date of the decision.
# A comment says why; the goal, the task and the decision are in the body of the pull request. Only comments are read: text inside a string
# (a generated identifier, a message) and the type parameters of a language are not comments, so there is no list of allowed lines.
# Files: tracked *.go *.dart *.rs *.sh, Makefile and make/*.mk, except testdata/, CHANGELOG.md and .github/.
# Usage: scripts/ci/comment-leak.sh [repository root (default: the one of this script)]
set -euo pipefail
root=${1:-$(cd "$(dirname "$0")/../.." && pwd)}
cd "$root"
git ls-files -z -- '*.go' '*.dart' '*.rs' '*.sh' 'Makefile' 'make/*.mk' ':!testdata' ':!CHANGELOG.md' ':!.github' |
  xargs -0 perl -e '
use strict; use warnings;
my $bad = 0;
my @pats = (
  [qr/\bG-?\d{1,2}\b/, "a goal number"],
  [qr/\b00\d{3}\b/, "a task number"],
  [qr/\b(?:DART|RUST|CORE)-\d+\b/, "a work item number"],
  [qr{^//[/!]?\s*(?:---\s*#\d+\b|#\d+:)}, "a numbered heading"],
  [qr/\b(?:user|operator|ユーザー)\b[^\n]{0,30}\b20\d\d-\d\d-\d\d\b/i, "who decided, and when"],
  [qr/\b20\d\d-\d\d-\d\d\b[^\n]{0,12}\b(?:user|operator)\b/i, "who decided, and when"],
);
sub comment_of {
  my ($file, $line, $st) = @_;
  my $hash = ($file =~ /\.(?:sh)$|(?:^|\/)Makefile$|\.mk$/);
  my $go = ($file =~ /\.go$/);
  my $q = $file =~ /\.rs$/ ? q(") : q("'"'"');
  my @c = split //, $line;
  my $i = 0;
  while ($i < @c) {
    my $ch = $c[$i];
    if ($$st) { $$st = 0 if $ch eq "`"; $i++; next; }
    if ($go && $ch eq "`") { $$st = 1; $i++; next; }
    if (index($q, $ch) >= 0) {
      my $e = $ch; $i++;
      while ($i < @c && $c[$i] ne $e) { $i++ if $c[$i] eq "\\"; $i++; }
      $i++; next;
    }
    if (!$hash && $ch eq "/" && ($c[$i+1] // "") eq "/") { return substr($line, $i); }
    if ($hash && $ch eq "#" && ($i == 0 || $c[$i-1] =~ /\s/)) { return substr($line, $i); }
    $i++;
  }
  return "";
}
for my $f (@ARGV) {
  open(my $h, "<", $f) or die "$f: $!";
  my $st = 0; my $n = 0;
  while (my $l = <$h>) {
    $n++; chomp $l;
    my $c = comment_of($f, $l, \$st);
    next if $c eq "";
    for my $p (@pats) {
      if ($c =~ $p->[0]) { print "$f:$n: $p->[1] in a comment: $c\n"; $bad = 1; last; }
    }
  }
}
exit($bad);
' || { echo "comment-leak: a comment names a goal, a task, a work item, a numbered heading or a decision; write why instead (see Documents of CLAUDE.md)" >&2; exit 1; }
