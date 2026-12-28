package invariants

import (
	"fmt"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

func checkRequirementTopicListed(g *ontology.Graph) []Violation {
	if len(g.Topics) == 0 {
		return nil
	}
	listed := ontology.TopicIDs(g)
	var out []Violation
	for _, r := range g.Requirements {
		topic := ontology.TopicOf(r)
		if r.Status == ontology.StatusREJECTED || (rules.Shelf{Topic: topic, Listed: listed}).IsInContents() {
			continue
		}
		message := fmt.Sprintf("topic %q is not in the manifest's topics %v; set the requirement's topic to one of them", topic, listed)
		if topic == "" {
			message = fmt.Sprintf("no topic: set one of the manifest's topics %v", listed)
		}
		out = append(out, Violation{Check: "check_requirement_topic_listed", ID: r.ID, Message: message})
	}
	return out
}

var _ = All.MustRegister("check_requirement_topic_listed", Invariant{
	Name:  "check_requirement_topic_listed",
	Canon: methodology.Requirement,
	Claim: "in a domain whose manifest lists topics, every requirement that is not rejected passes rules.Shelf.IsInContents",
	Rule:  "see rules.Shelf.IsInContents; the topic is Requirement.topic, else the file name of the first implemented_by; no-op without topics in manifest.json",
	Why:   "a requirement outside the table of contents is on no topic page, so a reader who follows the contents never meets it.",
	Check: checkRequirementTopicListed,
})
