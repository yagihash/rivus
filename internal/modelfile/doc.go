// Package modelfile reads the model files and the rule files: what a function does with values and a few other facts
// about a library (model files), and which sources must not reach which uses (rule files). Every file that is wrong is
// refused with a code, the file and line, what is wrong and how to fix it, since the writers of these files are agents.
//
// Load only checks the files. Set.Layer puts the bundled files, the user's files and what the flags say together; which
// of them wins is the table of testdata/precedence.md. Layered.RuleSet turns one model file of the result, with the rules,
// into the rule set of the analysis. The command does not read these files yet.
package modelfile
