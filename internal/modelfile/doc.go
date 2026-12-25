// Package modelfile reads the model files and the rule files: what a function does with values and a few other facts
// about a library (model files), and which sources must not reach which uses (rule files). Every file that is wrong is
// refused with a code, the file and line, what is wrong and how to fix it, since the writers of these files are agents.
//
// Nothing here applies one file to another: `extend` and `cancel` are read and checked for having a target, no more. The
// command does not read these files yet.
package modelfile
