package repohygiene

import (
	"os"
	"path/filepath"
	"testing"
)

// A topic page is read whole by a person or a model with a small context.
const topicPageLimit = 40_000

func TestTopicPagesStayReadable(t *testing.T) {
	t.Parallel()
	pages, err := filepath.Glob(filepath.Join("..", "..", "domains", "hotam-spec-self", "docs", "gen", "spec", "topic", "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("no topic pages found (err=%v)", err)
	}
	for _, page := range pages {
		info, err := os.Stat(page)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() > topicPageLimit {
			t.Errorf("%s has %d bytes, the limit is %d: split the topic", filepath.Base(page), info.Size(), topicPageLimit)
		}
	}
}
