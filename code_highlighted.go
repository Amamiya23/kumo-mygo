package kumo

import (
	"strconv"
	"strings"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/syntax"
)

// CodeHighlightedOptions configures the native syntax-highlighted block.
type CodeHighlightedOptions struct {
	// Language is a MyGo lexer name such as "go" or "json". Unknown
	// languages fall back to readable, selectable plain text.
	Language        string
	Plain           bool
	ShowLineNumbers bool
	// HighlightLines is a list of one-based line numbers to emphasize.
	HighlightLines []int
	Copy           bool
	MaxHeight      float32
}

// CodeHighlighted uses MyGo's Go-native lexer rather than Shiki. It preserves
// multiline lexer state, supports horizontal scrolling and copies exact source.
func CodeHighlighted(code string, opts ...CodeHighlightedOptions) ui.Element {
	o, k := first(opts), tok()
	panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if !o.Plain {
		panel.Style(style.Radius(6), style.BorderWidth(1), style.BorderColor(k.Fill), style.Background(k.Base))
	}
	spans, lineCount := codeSpans(code, o, k)
	panel.Children(func() {
		if o.Copy {
			ui.Row().Style(style.Justify(style.End), style.Padding(4, 8)).Children(func() { copyButton(code, SizeSM) })
		}
		scroll := ui.ScrollView().Style(style.Width(style.Fill), style.Overflow(style.ScrollBoth))
		if o.MaxHeight > 0 {
			scroll.Style(style.MaxHeight(o.MaxHeight))
		}
		if !o.Plain {
			scroll.Style(style.Padding(12))
		}
		scroll.Children(func() {
			ui.Row().Style(style.Align(style.Start), style.Gap(12), style.Font(k.MonoFont), style.FontSize(k.TextSM), style.FixedLineHeight(20)).Children(func() {
				if o.ShowLineNumbers && lineCount > 1 {
					var gutter strings.Builder
					for i := 1; i <= lineCount; i++ {
						if i > 1 {
							gutter.WriteByte('\n')
						}
						gutter.WriteString(strconv.Itoa(i))
					}
					ui.Text(gutter.String()).Style(style.TextAlign(style.End), style.TextColor(k.TextSubtle), style.NoShrink(true), style.NoWrap(true)).Unselectable()
				}
				ui.Spans(spans).Style(style.NoShrink(true), style.NoWrap(true), style.TextColor(k.TextDefault)).Selectable()
			})
		})
	})
	return panel
}

func codeSpans(code string, o CodeHighlightedOptions, k *theme.Tokens) ([]ui.Span, int) {
	lexer := syntax.LanguageNamed(o.Language)
	lines := strings.Split(code, "\n")
	highlighted := make(map[int]bool, len(o.HighlightLines))
	for _, i := range o.HighlightLines {
		highlighted[i] = true
	}
	var spans []ui.Span
	var tokens []syntax.Token
	var state uint64
	for i, line := range lines {
		bg := style.Color{}
		if highlighted[i+1] {
			bg = k.Brand.Alpha(.12)
		}
		appendSpan := func(text string, kind syntax.TokenKind) {
			if text == "" {
				return
			}
			a := style.TextColor(codeInk(k, kind))
			if bg.IsSet() {
				a = style.Of(a, style.TextBackground(bg))
			}
			spans = append(spans, ui.Span{Text: text, Style: a})
		}
		tokens = tokens[:0]
		if lexer != nil && lexer.Tokenizer != nil {
			tokens, state = lexer.Tokenizer.Tokenize(line, state, tokens)
		}
		pos := 0
		for _, token := range tokens {
			if token.End <= pos || token.End > len(line) {
				continue
			}
			appendSpan(line[pos:token.End], token.Kind)
			pos = token.End
		}
		appendSpan(line[pos:], syntax.TokenText)
		if i+1 < len(lines) {
			appendSpan("\n", syntax.TokenText)
		}
	}
	return spans, len(lines)
}

func codeInk(k *theme.Tokens, kind syntax.TokenKind) style.Color {
	switch kind {
	case syntax.TokenKeyword, syntax.TokenMeta, syntax.TokenOperator:
		return k.TextBrand
	case syntax.TokenString, syntax.TokenRegexp, syntax.TokenEscape, syntax.TokenInserted:
		return k.TextSuccess
	case syntax.TokenNumber, syntax.TokenConstant, syntax.TokenAttribute:
		return k.TextWarning
	case syntax.TokenFunction, syntax.TokenType, syntax.TokenTag, syntax.TokenLink:
		return k.TextLink
	case syntax.TokenComment:
		return k.TextSubtle
	case syntax.TokenDeleted, syntax.TokenInvalid:
		return k.TextDanger
	}
	return k.TextDefault
}
