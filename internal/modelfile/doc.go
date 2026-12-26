// Package modelfile reads the model files and the rule files: what a function does with values and a few other facts
// about a library (model files), and which sources must not reach which uses (rule files). Every file that is wrong is
// refused with a code, the file and line, what is wrong and how to fix it, since the writers of these files are agents.
//
// Load only checks the files. Set.Layer puts the bundled files, the user's files and what the flags say together; which
// of them wins is the table of testdata/precedence.md. Layered.RuleSet turns one file of the result, with the rules,
// into a rule set of the analysis. What rivus ships is read from these files (package model/builtin), and so are a user's
// files of this format; a user's file of the old format (OldFormat) is still read by model.Parse.
package modelfile
