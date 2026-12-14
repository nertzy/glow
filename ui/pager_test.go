package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestGlamourRenderTextSizing(t *testing.T) {
	t.Setenv("GLOW_TEXT_SIZING", "on")

	common := &commonModel{
		cfg: Config{
			GlamourEnabled:  true,
			GlamourStyle:    "dark",
			GlamourMaxWidth: 80,
		},
		styles: newStyles(true),
		width:  80,
		height: 24,
	}
	m := newPagerModel(common)
	m.currentDocument = markdown{Note: "test.md"}
	m.setSize(80, 24)

	out, _, err := glamourRender(m, "# Hello\n\n## World\n", false)
	if err != nil {
		t.Fatal(err)
	}
	// The dark style's H1 has a background color, which renders broken when
	// scaled, so it is left at normal size.
	if strings.Contains(out, "\x1b]66;s=3;") {
		t.Errorf("expected H1 with background to not be scaled, got %q", out)
	}
	if !strings.Contains(out, "Hello") {
		t.Errorf("expected H1 text in pager output, got %q", out)
	}
	if !strings.Contains(out, "\x1b]66;s=2;World\x1b\\") {
		t.Errorf("expected H2 at 2x scale in pager output, got %q", out)
	}
	if strings.Contains(out, "\x1b]6666;") {
		t.Errorf("expected no leftover markers in pager output, got %q", out)
	}
}

func TestGlamourRenderAutoWidthReflowsWider(t *testing.T) {
	common := &commonModel{
		cfg: Config{
			GlamourEnabled:   true,
			GlamourStyle:     "dark",
			GlamourMaxWidth:  50,
			GlamourAutoWidth: true,
		},
		styles: newStyles(true),
		width:  50,
		height: 24,
	}
	m := newPagerModel(common)
	m.currentDocument = markdown{Note: "test.md"}

	md := strings.Repeat("word ", 24) + "\n"
	m.setSize(50, 24)
	narrow, _, err := glamourRender(m, md, false)
	if err != nil {
		t.Fatal(err)
	}

	m.setSize(110, 24)
	wide, _, err := glamourRender(m, md, false)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(wide, "\n") >= strings.Count(narrow, "\n") {
		t.Errorf("expected wider viewport to reflow into fewer lines: narrow=%d wide=%d",
			strings.Count(narrow, "\n"), strings.Count(wide, "\n"))
	}
}

func TestGlamourRenderBlockquoteKeepsPipeOnWrappedLines(t *testing.T) {
	common := &commonModel{
		cfg: Config{
			GlamourEnabled:  true,
			GlamourStyle:    "light",
			GlamourMaxWidth: 80,
		},
		styles: newStyles(false),
		width:  81,
		height: 24,
	}
	m := newPagerModel(common)
	m.currentDocument = markdown{Note: "test.md"}
	m.setSize(81, 24)

	md := "> Write the browser-primitive, MDN compatibility, and Website Specification lookup rules into the dashboard docs, reconcile the conflicting Safari baseline, and update the audit skill.\n"
	out, _, err := glamourRender(m, md, false)
	if err != nil {
		t.Fatal(err)
	}

	for i, line := range strings.Split(out, "\n") {
		plain := strings.TrimSpace(ansi.Strip(line))
		if plain == "" {
			continue
		}
		if !strings.HasPrefix(plain, "│") {
			t.Errorf("line %d lost blockquote pipe: %q", i, plain)
		}
	}
}
