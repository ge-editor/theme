package theme

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v3"
)

// --- Special characters ---
const (
	MarkTab       = '»'
	MarkNewline   = '¬'
	LF_WIDTH      = 1
	MarkEOF       = '~'
	MarkEOF_WIDTH = 1
	MarkContinue  = '⁃'

	Ellipsis       = '…'
	Ellipsis_WIDTH = 2
)

const (
	DefaultColorForegroundRed   = 212
	DefaultColorForegroundGreen = 212
	DefaultColorForegroundBlue  = 212

	DefaultColorBackgroundRed   = 30
	DefaultColorBackgroundGreen = 30
	DefaultColorBackgroundBlue  = 30
)

// Restore the editor's default foreground and background colors
// for IME preedit rendering.
func RestoreTerminalAttributes() {
	fmt.Fprintf(os.Stdout,
		"\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm",
		DefaultColorForegroundRed, DefaultColorForegroundGreen, DefaultColorForegroundBlue,
		DefaultColorBackgroundRed, DefaultColorBackgroundGreen, DefaultColorBackgroundBlue,
	)
}

// Backgrounds drawn on top of the default style.
var (
	ColorDefaultBackground = tcell.NewRGBColor(
		DefaultColorBackgroundRed,
		DefaultColorBackgroundGreen,
		DefaultColorBackgroundBlue,
	)

	// The logical row that has the cursor.
	ColorCursorLineBackground = tcell.NewRGBColor(46, 50, 62)

	// The files that git ignores, in the file list of the explorer.
	ColorExplorerGitIgnored = tcell.NewRGBColor(118, 118, 118)
	// The same row, in the area beyond the recommended column width.
	ColorCursorLineColumnOverBackground = tcell.NewRGBColor(66, 30, 56)
	// The line number of the cursor row.
	ColorCursorLineNumberBackground = tcell.NewRGBColor(70, 70, 70)
	// The line number area: the background of ColorLineNumber, for what is
	// drawn on it with its own colours (see editorleaf.GutterMarks).
	ColorLineNumberBackground = tcell.NewRGBColor(40, 40, 40)

	// Spaces and tabs at the end of a line.
	ColorTrailingWhitespaceBackground = tcell.NewRGBColor(120, 36, 36)

	// Marks. The newest mark of the file is drawn in another color.
	ColorMarkBackground     = tcell.NewRGBColor(52, 60, 150)
	ColorLastMarkBackground = tcell.NewRGBColor(176, 120, 0)

	// The cursor. It has a color of its own, bright, because a terminal that
	// draws the cursor in the colors of the text under it (reverse video)
	// shows a dark block over dark text.
	// ColorCursor = tcell.NewRGBColor(210, 210, 210)

	// The cursors of the multicursor mode.
	ColorMultiCursorForeground = tcell.NewRGBColor(0, 0, 0)
	ColorMultiCursorBackground = tcell.NewRGBColor(0, 190, 190)
)

var (
	// --- Basic styles ---
	ColorDefault = tcell.StyleDefault.
			Foreground(tcell.NewRGBColor(
			DefaultColorForegroundRed,
			DefaultColorForegroundGreen,
			DefaultColorForegroundBlue,
		)).
		Background(tcell.NewRGBColor(
			DefaultColorBackgroundRed,
			DefaultColorBackgroundGreen,
			DefaultColorBackgroundBlue,
		)).
		Underline(tcell.NewRGBColor(124, 124, 124)) // Underline color. The cursor row is no longer underlined (see ColorCursorLineBackground)

	ColorColumnLimitOverflowBackground = tcell.NewRGBColor(44, 10, 33)

	// --- Mode line ---
	/* 	ColorModeLineActive = tcell.StyleDefault.
	   				Foreground(tcell.NewRGBColor(0, 0, 0)).
	   				Background(tcell.NewRGBColor(10, 173, 169))

	   	ColorModelineInactive = ColorDefault.
	   				Foreground(tcell.NewRGBColor(119, 136, 153)).
	   				Reverse(true)
	*/
	// 明るめの青（起点）
	ColorModeLineActive1 = tcell.StyleDefault.
				Foreground(tcell.NewRGBColor(244, 244, 244)).
				Background(tcell.NewRGBColor(55, 76, 147))

	// 少しトーンを落とした青
	ColorModeLineActive2 = tcell.StyleDefault.
				Foreground(tcell.NewRGBColor(244, 244, 244)).
				Background(tcell.NewRGBColor(48, 66, 126))

	// さらに暗くした落ち着いた青
	//ColorModeLineActive3 = tcell.StyleDefault.
	//			Foreground(tcell.NewRGBColor(244, 244, 244)).
	//			Background(tcell.NewRGBColor(41, 56, 105))

	// 青からダークグレーへの中間色（背景をわずかに青みがかった暗色にし、文字色を馴染ませる）
	//ColorModeLineActive4 = tcell.StyleDefault.
	//			Foreground(tcell.NewRGBColor(244, 244, 244)).
	// Foreground(tcell.NewRGBColor(210, 218, 230)).
	//	Background(tcell.NewRGBColor(38, 46, 70))

	// The mark of a file that was deleted on disk.
	// ColorModeLineDeleted = ColorModeLineActive2.
	// Foreground(tcell.NewRGBColor(255, 255, 255)).
	//	Foreground(tcell.NewRGBColor(178, 34, 34)) // .
	// Bold(true)
	ColorModeLineDeleted = tcell.NewRGBColor(178, 34, 34)

	// 落ち着いたダークグレー（終点）
	ColorModelineInactive = tcell.StyleDefault.
				Foreground(tcell.NewRGBColor(180, 180, 180)).
		// Background(tcell.NewRGBColor(32, 45, 65))
		Background(tcell.NewRGBColor(38, 46, 70))

	// Split leaf bar
	ColorRightbar = ColorDefault.
			Foreground(tcell.NewRGBColor(128, 128, 128)).
			Background(tcell.NewRGBColor(28, 28, 28))

	/* // Line numbers
	ColorLineNumber = ColorDefault.
			Foreground(tcell.NewRGBColor(128, 128, 128)).
			Background(tcell.NewRGBColor(40, 40, 40))
		// Background(tcell.NewRGBColor(51, 51, 51))
		// Background(tcell.NewRGBColor(32, 32, 32))

	ColorLineNumberOnEvenPage = ColorDefault.
					Foreground(tcell.NewRGBColor(152, 168, 164)).
					Background(tcell.NewRGBColor(40, 40, 40))
		// Background(tcell.NewRGBColor(51, 51, 51))
		// Background(tcell.NewRGBColor(32, 32, 32))
	*/

	// Line numbers
	ColorLineNumber = ColorDefault.
			Foreground(tcell.NewRGBColor(128, 152, 128)).
			Background(tcell.NewRGBColor(40, 40, 40))

	ColorLineNumberOnEvenPage = ColorDefault.
					Foreground(tcell.NewRGBColor(152, 144, 86)).
					Background(tcell.NewRGBColor(40, 40, 40))

	ColorEchoLine = ColorDefault.
			Foreground(tcell.NewRGBColor(168, 168, 168)).
		//Background(tcell.NewRGBColor(40, 40, 40))
		Background(tcell.NewRGBColor(30, 35, 55))

	// Echo message styles retain the echo line background and change its foreground.
	ColorEchoBlue  = ColorEchoLine.Foreground(tcell.NewRGBColor(86, 156, 214))
	ColorEchoGreen = ColorEchoLine.Foreground(tcell.NewRGBColor(106, 153, 85))
	// ColorEchoLine.Foreground(tcell.NewRGBColor(85, 220, 71))
	ColorEchoYellow = ColorEchoLine.Foreground(tcell.NewRGBColor(220, 220, 170))
	ColorEchoRed    = ColorEchoLine.Foreground(tcell.NewRGBColor(244, 71, 71))

	// --- Popup menu ---
	ColorPopupmenuForeground = ColorDefault.
					Foreground(tcell.NewRGBColor(250, 235, 215)).
					Background(tcell.NewRGBColor(0, 139, 139))

	ColorPopupmenuBackground = ColorDefault.
					Foreground(tcell.NewRGBColor(0, 0, 0)).
					Background(tcell.NewRGBColor(119, 136, 153))

	// --- Special characters, whitespace, and control characters ---
	ColorTab          = ColorDefault.Foreground(tcell.NewRGBColor(47, 79, 79))
	ColorSpace        = ColorDefault.Background(tcell.NewRGBColor(47, 79, 79))
	ColorMarkContinue = ColorDefault.Foreground(tcell.NewRGBColor(47, 79, 79))
	ColorMarkNewline  = ColorDefault.Foreground(tcell.NewRGBColor(47, 79, 79))
	ColorMarkEOF      = ColorDefault.Foreground(tcell.NewRGBColor(138, 43, 226))
	ColorMarkFold     = ColorDefault.Foreground(tcell.NewRGBColor(138, 43, 226)) // "..." after a folded row
	ColorControlCode  = ColorDefault.Foreground(tcell.NewRGBColor(255, 0, 0))

	// --- Search ---
	ColorFind                = ColorDefault.Foreground(tcell.NewRGBColor(255, 0, 0))
	ColorSearchFound         = ColorDefault.Background(tcell.NewRGBColor(0, 100, 0))
	ColorSearchFoundOnCursor = ColorDefault.Background(tcell.NewRGBColor(255, 69, 0))

	// --- Marks (the Color of the spans in highlight.LayerMark) ---
	ColorMark     = ColorDefault.Background(ColorMarkBackground)
	ColorLastMark = ColorDefault.Background(ColorLastMarkBackground)
)

// jsKeywordColor is the color of the keywords of JavaScript (the same as the
// keywords of Go).
var jsKeywordColor = ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)) // #569CD6

// The colors of C and C++ (the "c." keys of CodeColors).
var (
	cKeywordColor   = ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214))  // #569CD6
	cDirectiveColor = ColorDefault.Foreground(tcell.NewRGBColor(197, 134, 192)) // #C586C0
	cStringColor    = ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)) // #CE9178
	cCommentColor   = ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85))  // #6A9955

	// The variables of PHP ($name), which are colored: #9CDCFE.
	phpVariableColor = ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254))

	// The colors of CSS and SCSS (the "css." keys of CodeColors).
	cssSelectorColor = ColorDefault.Foreground(tcell.NewRGBColor(215, 186, 125)) // tags, classes, ids: #D7BA7D
	cssPropertyColor = ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)) // #9CDCFE
	cssValueColor    = ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)) // #CE9178
	cssNumberColor   = ColorDefault.Foreground(tcell.NewRGBColor(181, 206, 168)) // with its unit: #B5CEA8
	cssFunctionColor = ColorDefault.Foreground(tcell.NewRGBColor(220, 220, 170)) // #DCDCAA
)

// --- Colors by node type (syntax highlighting) ---
var CodeColors = map[string]tcell.Style{
	// Go
	"interpreted_string_literal": ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // String: #ce9178
	"comment":                    ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85)),  // Comment: #6a9955
	"url":                        ColorDefault.Foreground(tcell.NewRGBColor(78, 201, 176)),  // URL / type: #4ec9b0
	// "identifier":                 ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)), // Identifier / variable: #9cdcfe
	"string": ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // String: #ce9178
	// "number":                     ColorDefault.Foreground(tcell.NewRGBColor(181, 206, 168)), // Number: #b5cea8
	// "int_literal":                ColorDefault.Foreground(tcell.NewRGBColor(181, 206, 168)), // Integer literal: #b5cea8
	// "slice_type":                 ColorDefault.Foreground(tcell.NewRGBColor(78, 201, 176)),  // Type: #4ec9b0

	// Go言語（Go言語仕様で定義されている25個の予約語
	"var":         ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"const":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"func":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"type":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"package":     ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"import":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"if":          ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"else":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"switch":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"case":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"default":     ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"fallthrough": ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"for":         ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"range":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"break":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"continue":    ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"goto":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"return":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"select":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"struct":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"interface":   ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"map":         ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"chan":        ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"go":          ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6
	"defer":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)), // #569CD6

	// JavaScript: the keywords that Go does not have (the ones they share,
	// var const if else switch case default for break continue return import,
	// are above), and the literals. The template literal is colored by the
	// parser itself (language/treesitter/javascript.go), because the code of
	// its ${...} must not be painted as a string.
	"function":   jsKeywordColor,
	"class":      jsKeywordColor,
	"let":        jsKeywordColor,
	"new":        jsKeywordColor,
	"delete":     jsKeywordColor,
	"typeof":     jsKeywordColor,
	"instanceof": jsKeywordColor,
	"void":       jsKeywordColor,
	"in":         jsKeywordColor,
	"of":         jsKeywordColor,
	"do":         jsKeywordColor,
	"while":      jsKeywordColor,
	"try":        jsKeywordColor,
	"catch":      jsKeywordColor,
	"finally":    jsKeywordColor,
	"throw":      jsKeywordColor,
	"async":      jsKeywordColor,
	"await":      jsKeywordColor,
	"yield":      jsKeywordColor,
	"extends":    jsKeywordColor,
	"static":     jsKeywordColor,
	"get":        jsKeywordColor,
	"set":        jsKeywordColor,
	"export":     jsKeywordColor,
	"from":       jsKeywordColor,
	"as":         jsKeywordColor,
	"with":       jsKeywordColor,
	"debugger":   jsKeywordColor,
	"this":       jsKeywordColor,
	"super":      jsKeywordColor,
	"true":       jsKeywordColor,
	"false":      jsKeywordColor,
	"null":       jsKeywordColor,
	"undefined":  jsKeywordColor,

	// A regular expression literal (#d16969) and the #! line (as a comment).
	"regex":          ColorDefault.Foreground(tcell.NewRGBColor(209, 105, 105)),
	"hash_bang_line": ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85)),

	// その他 追加 キーワード
	// "keyword":          ColorDefault.Foreground(tcell.NewRGBColor(197, 134, 192)), // Keyword: #c586c0
	// "function":         ColorDefault.Foreground(tcell.NewRGBColor(220, 220, 170)), // Function: #dcdcaa
	// "boolean":          ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)),  // Boolean: #569cd6
	// "field_identifier": ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)), // Field: #9cdcfe
	// "operator":         ColorDefault.Foreground(tcell.NewRGBColor(212, 212, 212)), // Operator: #d4d4d4

	// HUNG UP
	// "escape_sequence":  ColorDefault.Foreground(tcell.NewRGBColor(215, 186, 125)), // Escape: #d7ba7d

	// Markdown
	"atx_heading":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)).Bold(true), // String: #569CD6
	"setext_heading":    ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)).Bold(true), // String: #569CD6
	"block_quote":       ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"list_marker":       ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"fenced_code_block": ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"code_span":         ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"emphasis":          ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"strong_emphasis":   ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"strikethrough":     ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"link":              ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"image":             ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"link_destination":  ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"link_title":        ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178
	"html_tag":          ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),           // String: #ce9178

	// HTML (language/treesitter/html.go): keyed "html."+node kind, so that
	// the punctuation of the tags does not color the operators "<" and ">"
	// of the other languages. The colors of VS Code (Dark+).
	"html.tag_name":               ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)),  // #569CD6
	"html.erroneous_end_tag_name": ColorDefault.Foreground(tcell.NewRGBColor(244, 71, 71)),   // an end tag without its start: #F44747
	"html.attribute_name":         ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)), // #9CDCFE
	"html.attribute_value":        ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // #CE9178
	"html.quoted_attribute_value": ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // with its quotes
	"html.comment":                ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85)),  // #6A9955
	"html.doctype":                ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)),  // <!DOCTYPE html>
	"html.entity":                 ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)),  // &amp;
	"html.<":                      ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)), // the brackets of the tags: #808080
	"html.>":                      ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)),
	"html.</":                     ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)),
	"html./>":                     ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)),

	// C and C++ (language/treesitter/c.go): keyed "c."+node kind, so that
	// the keywords that other languages share (enum, class ...) are not
	// colored there. The colors of VS Code (Dark+).
	"c.comment":            cCommentColor,
	"c.string_literal":     cStringColor,
	"c.char_literal":       cStringColor,
	"c.raw_string_literal": cStringColor,
	"c.system_lib_string":  cStringColor, // <stdio.h>

	// The preprocessor: #C586C0.
	"c.#include":          cDirectiveColor,
	"c.#define":           cDirectiveColor,
	"c.#if":               cDirectiveColor,
	"c.#ifdef":            cDirectiveColor,
	"c.#ifndef":           cDirectiveColor,
	"c.#elif":             cDirectiveColor,
	"c.#elifdef":          cDirectiveColor,
	"c.#elifndef":         cDirectiveColor,
	"c.#else":             cDirectiveColor,
	"c.#endif":            cDirectiveColor,
	"c.preproc_directive": cDirectiveColor, // #pragma, #error, #line ...
	"c.defined":           cDirectiveColor,

	// The keywords of C, and the types that are keywords.
	"c.primitive_type": cKeywordColor, // int, char, size_t ...
	"c.signed":         cKeywordColor,
	"c.unsigned":       cKeywordColor,
	"c.long":           cKeywordColor,
	"c.short":          cKeywordColor,
	"c.if":             cKeywordColor,
	"c.else":           cKeywordColor,
	"c.for":            cKeywordColor,
	"c.while":          cKeywordColor,
	"c.do":             cKeywordColor,
	"c.switch":         cKeywordColor,
	"c.case":           cKeywordColor,
	"c.default":        cKeywordColor,
	"c.break":          cKeywordColor,
	"c.continue":       cKeywordColor,
	"c.goto":           cKeywordColor,
	"c.return":         cKeywordColor,
	"c.struct":         cKeywordColor,
	"c.union":          cKeywordColor,
	"c.enum":           cKeywordColor,
	"c.typedef":        cKeywordColor,
	"c.static":         cKeywordColor,
	"c.extern":         cKeywordColor,
	"c.const":          cKeywordColor,
	"c.volatile":       cKeywordColor,
	"c.restrict":       cKeywordColor,
	"c.__restrict__":   cKeywordColor,
	"c._Atomic":        cKeywordColor,
	"c._Noreturn":      cKeywordColor,
	"c.noreturn":       cKeywordColor,
	"c.inline":         cKeywordColor,
	"c.__inline":       cKeywordColor,
	"c.__inline__":     cKeywordColor,
	"c.register":       cKeywordColor,
	"c.auto":           cKeywordColor,
	"c.thread_local":   cKeywordColor,
	"c._Thread_local":  cKeywordColor,
	"c.__thread":       cKeywordColor,
	"c.constexpr":      cKeywordColor,
	"c.sizeof":         cKeywordColor,
	"c.offsetof":       cKeywordColor,
	"c._Alignof":       cKeywordColor,
	"c.alignof":        cKeywordColor,
	"c._alignof":       cKeywordColor,
	"c.__alignof__":    cKeywordColor,
	"c._Generic":       cKeywordColor,
	"c.__attribute__":  cKeywordColor,
	"c.__extension__":  cKeywordColor,
	"c.asm":            cKeywordColor,
	"c.__asm__":        cKeywordColor,
	"c.true":           cKeywordColor,
	"c.false":          cKeywordColor,
	"c.null":           cKeywordColor, // NULL

	// The keywords of C++.
	"c.class":         cKeywordColor,
	"c.namespace":     cKeywordColor,
	"c.template":      cKeywordColor,
	"c.typename":      cKeywordColor,
	"c.public":        cKeywordColor,
	"c.private":       cKeywordColor,
	"c.protected":     cKeywordColor,
	"c.virtual":       cKeywordColor,
	"c.override":      cKeywordColor,
	"c.final":         cKeywordColor,
	"c.explicit":      cKeywordColor,
	"c.friend":        cKeywordColor,
	"c.using":         cKeywordColor,
	"c.operator":      cKeywordColor,
	"c.new":           cKeywordColor,
	"c.delete":        cKeywordColor,
	"c.mutable":       cKeywordColor,
	"c.consteval":     cKeywordColor,
	"c.constinit":     cKeywordColor,
	"c.noexcept":      cKeywordColor,
	"c.throw":         cKeywordColor,
	"c.try":           cKeywordColor,
	"c.catch":         cKeywordColor,
	"c.decltype":      cKeywordColor,
	"c.static_assert": cKeywordColor,
	"c.concept":       cKeywordColor,
	"c.requires":      cKeywordColor,
	"c.co_await":      cKeywordColor,
	"c.co_return":     cKeywordColor,
	"c.co_yield":      cKeywordColor,
	"c.export":        cKeywordColor,
	"c.import":        cKeywordColor,
	"c.module":        cKeywordColor,
	"c.this":          cKeywordColor,
	"c.nullptr":       cKeywordColor,

	// PHP (language/treesitter/php.go): keyed "php."+node kind, like C. The
	// text of the double-quoted strings and heredocs is colored by the
	// parser with "php.string", around the code inside them.
	"php.comment":        cCommentColor,
	"php.string":         cStringColor, // 'single quoted'
	"php.nowdoc":         cStringColor,
	"php.variable_name":  phpVariableColor, // $name, also inside a string
	"php.php_tag":        cKeywordColor,    // <?php <?=
	"php.?>":             cKeywordColor,
	"php.primitive_type": cKeywordColor, // int, string, void ...
	"php.cast_type":      cKeywordColor, // (int)
	"php.boolean":        cKeywordColor,
	"php.null":           cKeywordColor,

	"php.function":     cKeywordColor,
	"php.fn":           cKeywordColor,
	"php.class":        cKeywordColor,
	"php.interface":    cKeywordColor,
	"php.trait":        cKeywordColor,
	"php.enum":         cKeywordColor,
	"php.extends":      cKeywordColor,
	"php.implements":   cKeywordColor,
	"php.namespace":    cKeywordColor,
	"php.use":          cKeywordColor,
	"php.as":           cKeywordColor,
	"php.insteadof":    cKeywordColor,
	"php.new":          cKeywordColor,
	"php.clone":        cKeywordColor,
	"php.instanceof":   cKeywordColor,
	"php.public":       cKeywordColor,
	"php.protected":    cKeywordColor,
	"php.private":      cKeywordColor,
	"php.static":       cKeywordColor,
	"php.abstract":     cKeywordColor,
	"php.final":        cKeywordColor,
	"php.readonly":     cKeywordColor,
	"php.const":        cKeywordColor,
	"php.var":          cKeywordColor,
	"php.global":       cKeywordColor,
	"php.if":           cKeywordColor,
	"php.else":         cKeywordColor,
	"php.elseif":       cKeywordColor,
	"php.endif":        cKeywordColor,
	"php.switch":       cKeywordColor,
	"php.endswitch":    cKeywordColor,
	"php.case":         cKeywordColor,
	"php.default":      cKeywordColor,
	"php.match":        cKeywordColor,
	"php.for":          cKeywordColor,
	"php.endfor":       cKeywordColor,
	"php.foreach":      cKeywordColor,
	"php.endforeach":   cKeywordColor,
	"php.while":        cKeywordColor,
	"php.endwhile":     cKeywordColor,
	"php.do":           cKeywordColor,
	"php.break":        cKeywordColor,
	"php.continue":     cKeywordColor,
	"php.goto":         cKeywordColor,
	"php.return":       cKeywordColor,
	"php.yield":        cKeywordColor,
	"php.try":          cKeywordColor,
	"php.catch":        cKeywordColor,
	"php.finally":      cKeywordColor,
	"php.throw":        cKeywordColor,
	"php.echo":         cKeywordColor,
	"php.print":        cKeywordColor,
	"php.unset":        cKeywordColor,
	"php.isset":        cKeywordColor,
	"php.empty":        cKeywordColor,
	"php.list":         cKeywordColor,
	"php.array":        cKeywordColor,
	"php.declare":      cKeywordColor,
	"php.enddeclare":   cKeywordColor,
	"php.require":      cKeywordColor,
	"php.require_once": cKeywordColor,
	"php.include":      cKeywordColor,
	"php.include_once": cKeywordColor,
	"php.and":          cKeywordColor,
	"php.or":           cKeywordColor,
	"php.xor":          cKeywordColor,
	"php.exit":         cKeywordColor,

	// CSS and SCSS (language/treesitter/css.go): keyed "css."+node kind,
	// like C. "css.variable" and "css.mixin_name" are given by the parser
	// (a $name: of SCSS, and the name of a @mixin, @function or @include).
	"css.comment":            cCommentColor,
	"css.js_comment":         cCommentColor, // // of SCSS
	"css.tag_name":           cssSelectorColor,
	"css.class_name":         cssSelectorColor,
	"css.id_name":            cssSelectorColor,
	"css.namespace_name":     cssSelectorColor,
	"css.nesting_selector":   cssSelectorColor, // &
	"css.universal_selector": cssSelectorColor, // *
	"css.placeholder":        cssSelectorColor, // %name of SCSS
	"css..":                  cssSelectorColor, // .class
	"css.#":                  cssSelectorColor, // #id (the parser leaves the # of #fafafa to the value)
	"css.::":                 cssSelectorColor, // ::before
	"css.property_name":      cssPropertyColor,
	"css.feature_name":       cssPropertyColor, // (max-width: ...)
	"css.attribute_name":     cssPropertyColor, // [href]
	"css.variable":           cssPropertyColor, // $name of SCSS
	"css.plain_value":        cssValueColor,    // red, none, solid ...
	"css.color_value":        cssValueColor,    // #fafafa
	"css.string_value":       cssValueColor,
	"css.grid_value":         cssValueColor,
	"css.integer_value":      cssNumberColor,
	"css.float_value":        cssNumberColor,
	"css.function_name":      cssFunctionColor, // calc(, url(, rgba(
	"css.keyframes_name":     cssFunctionColor,
	"css.mixin_name":         cssFunctionColor,
	"css.important":          cKeywordColor, // !important
	"css.keyword_query":      cKeywordColor, // screen, print
	"css.and":                cKeywordColor,
	"css.or":                 cKeywordColor,
	"css.not":                cKeywordColor,
	"css.only":               cKeywordColor,
	"css.of":                 cKeywordColor,
	"css.from":               cKeywordColor, // @keyframes, @for
	"css.to":                 cKeywordColor,
	"css.through":            cKeywordColor,
	"css.in":                 cKeywordColor,
	"css.if":                 cKeywordColor,   // @else if
	"css.at_keyword":         cDirectiveColor, // an at-rule the grammar does not know: @font-face, @layer ...
	"css.@charset":           cDirectiveColor,
	"css.@import":            cDirectiveColor,
	"css.@keyframes":         cDirectiveColor,
	"css.@media":             cDirectiveColor,
	"css.@namespace":         cDirectiveColor,
	"css.@scope":             cDirectiveColor,
	"css.@supports":          cDirectiveColor,
	"css.@use":               cDirectiveColor, // the at-rules of SCSS
	"css.@forward":           cDirectiveColor,
	"css.@mixin":             cDirectiveColor,
	"css.@include":           cDirectiveColor,
	"css.@function":          cDirectiveColor,
	"css.@return":            cDirectiveColor,
	"css.@extend":            cDirectiveColor,
	"css.@if":                cDirectiveColor,
	"css.@else":              cDirectiveColor,
	"css.@each":              cDirectiveColor,
	"css.@for":               cDirectiveColor,
	"css.@while":             cDirectiveColor,
	"css.@at-root":           cDirectiveColor,
	"css.@debug":             cDirectiveColor,
	"css.@warn":              cDirectiveColor,
	"css.@error":             cDirectiveColor,

	// Org (language/org)
	"org.level1":     ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)).Bold(true), // headlines, by level
	"org.level2":     ColorDefault.Foreground(tcell.NewRGBColor(78, 201, 176)).Bold(true),
	"org.level3":     ColorDefault.Foreground(tcell.NewRGBColor(220, 220, 170)).Bold(true),
	"org.level4":     ColorDefault.Foreground(tcell.NewRGBColor(197, 134, 192)).Bold(true),
	"org.todo":       ColorDefault.Foreground(tcell.NewRGBColor(244, 71, 71)).Bold(true),   // TODO keywords
	"org.done":       ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85)).Bold(true),  // DONE keywords
	"org.priority":   ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)).Bold(true), // [#A]
	"org.tag":        ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)),            // :tag:
	"org.special":    ColorDefault.Foreground(tcell.NewRGBColor(197, 134, 192)),            // SCHEDULED: ...
	"org.date":       ColorDefault.Foreground(tcell.NewRGBColor(181, 206, 168)),            // <2026-12-03 Thu>
	"org.meta":       ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)),            // #+KEYWORD:, #+BEGIN_
	"org.meta.value": ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)),
	"org.block":      ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // the lines of a block, : fixed width
	"org.comment":    ColorDefault.Foreground(tcell.NewRGBColor(106, 153, 85)),
	"org.drawer":     ColorDefault.Foreground(tcell.NewRGBColor(128, 128, 128)), // :PROPERTIES: :END:
	"org.property":   ColorDefault.Foreground(tcell.NewRGBColor(156, 220, 254)), // :KEY:
	"org.table":      ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)),
	"org.list":       ColorDefault.Foreground(tcell.NewRGBColor(215, 186, 125)), // bullets
	"org.checkbox":   ColorDefault.Foreground(tcell.NewRGBColor(215, 186, 125)).Bold(true),
	"org.bold":       ColorDefault.Bold(true),
	"org.italic":     ColorDefault.Italic(true),
	"org.underline":  ColorDefault.Underline(true),
	"org.verbatim":   ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // =verbatim=
	"org.code":       ColorDefault.Foreground(tcell.NewRGBColor(206, 145, 120)), // ~code~
	"org.strike":     ColorDefault.StrikeThrough(true),
	"org.link":       ColorDefault.Foreground(tcell.NewRGBColor(86, 156, 214)).Underline(true),

	// "default": ColorDefault,
}
