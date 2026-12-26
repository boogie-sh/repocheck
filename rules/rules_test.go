package rules

import (
	"testing"

	"github.com/boogie-sh/groove/groovetest"
)

func TestDoc(t *testing.T) { groovetest.CheckDoc(t, Set()) }
