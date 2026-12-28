// Package rules holds the rules of a well-formed graph, each as a method of a
// small object. The method's comment is the text of the requirement, its test
// shows the rule on examples, and the checks in internal/invariants call the
// same method for every node of a graph.
//
// An object carries only what its rule needs, so an example reads at a glance.
package rules
