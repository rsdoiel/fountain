// Package fountain supports encoding/decoding fountain formatted screenplays.
//
// @author R. S. Doiel, <rsdoiel@gmail.com>
//
// Copyright (C) 2017-2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
package fountain

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"regexp"
	"strings"

	// 3rd Party package
	"gopkg.in/yaml.v3"
)

const (
	//
	// Types used in ElementSettings and Paragraph elements
	//

	// GeneralTextType - not specific formatting, treat as plain text
	GeneralTextType = iota
	// EmptyType An empty line(s), block of whitepace, can occur on title page or script page(s)
	EmptyType
	// TitlePageType - something that only happens on the title page.
	// NOTE: Title page elents have a .Name value which is my best guess about the content.
	TitlePageType
	// SceneHeadingType - exists in the script pages, it is for scene headings
	SceneHeadingType
	// ActionType - designates an action block in the script page(s)
	ActionType
	// CharacterType - designates a CHARACTER heading for dialog
	CharacterType
	// DialogueType - holds a block of dialogue
	DialogueType
	// ParentheticalType - holds any parenthetical statement after CharacterType and before DialogueType
	ParentheticalType
	// TransitionType - scene transition instructions, these are minimal in most scripts now, e.g. FADE IN:, FADE TO BLACK:, THE END.
	TransitionType
	// ShotType - Goes in the screen heading line
	ShotType
	// LyricType - holds lyrics to be sung
	LyricType
	// NoteType - holds a script note
	NoteType
	// BoneyardType - blocks of cut material that haven't been removed
	BoneyardType
	// SectionType - is a markdown like title/heading, not normally display in output but used for navigation in text
	SectionType
	// SynopsisType - used as internal documentation, not normally displayed in output
	SynopsisType

	//
	// In line Styling, important in hinting for CSS generation, some text modifications in pretty printing
	//

	// UnderlineStyle - show underlined, in CSS "text-decoration:underline;"
	UnderlineStyle
	// ItalicStyle - show as italics (e.g. <i>, <em> in HTML)
	ItalicStyle
	// BoldStyle - show as boldface or strong (e.g. <b>, <strong> in HTML)
	BoldStyle
	// AllCapsStyle - will transform the text to uppercase, could also trigger CSS "text-transform: uppercase;"
	AllCapsStyle
	// Strikethrough - generates strikethrough in CSS
	Strikethrough

	// Alignments

	// CenterAlignment - center text or block
	CenterAlignment
	// LeftAlignment - left align text or block
	LeftAlignment
	// RightAlignment - right align text of block
	RightAlignment

	// PageFeed - inject a page feed or <hr> in HTML
	PageFeed
)

var (
	reSceneNo = regexp.MustCompile(`#*#$`)
	// reScenePrefix is a scene heading's opening word, on an upper cased
	// line: INT, EXT, EST or I/E followed by ".", "/" or a space.
	reScenePrefix = regexp.MustCompile(`^(INT|EXT|EST|I/E)(\.|/|\s)`)
	// reForcedScene is a heading forced with "."; ".." and "..." are not.
	reForcedScene = regexp.MustCompile(`^\.[\p{L}\p{N}]`)
	// reTitleKey is a title page "Key:" line. It can not open with a
	// forcing marker or other Fountain syntax.
	reTitleKey = regexp.MustCompile(`^[^\s:!@~.>#=\[/][^:]*:`)
	// reSceneNumber captures the scene number a writer puts at the end of a
	// scene heading, e.g. "INT. KITCHEN - DAY #12A#".
	reSceneNumber = regexp.MustCompile(`\s#([A-Za-z0-9.\-]+)#\s*$`)
	// MaxWidth used to set width for Fountain text output in String()
	MaxWidth = 64
	// AsHTMLPage if true generate the HTML header and footer blocks
	AsHTMLPage = false
	// InlineCSS sets behavior of including style elements with CSS in ToHTML()
	InlineCSS = false
	// LinkCSS sets behavior of including link element pointing to CSS file in ToHTML()
	LinkCSS = false
	// CSS holds the filename to use generating CSS links or reading
	// in a customized version of the CSS. Defaults to "fountain.css".
	CSS = "fountain.css"
	// ShowSection - preserve section markers in output (e.g. when pretty printing a working draft)
	ShowSection = false
	// ShowSynopsis - preserve synopsis in output (e.g. when pretty printing a working draft)
	ShowSynopsis = false
	// ShowNotes - preserve notes in output (e.g. when pretty printing a working draft)
	ShowNotes = false
	// ShowBoneyard - preserve boneyard text in HTML output. String() always keeps it.
	ShowBoneyard = false

	// Pretty Print - will pretty print for output (e.g. when turning into
	// JSON, use MarshalIndent)
	PrettyPrint = false
)

// Fountain is the document container. It is the type returned by Parse() and ParseFile()
//
//	screenplay, _ := ParseFile("screenplay.fountain")
//	fmt.Println(screenplay.String())
type Fountain struct {
	TitlePage []*Element
	Elements  []*Element
}

// Element holds the parsed token in either the title page of the document or
// scene list parts.
type Element struct {
	Type    int    `json:"type" yaml:"type"`
	Name    string `json:"name,omitempty" yaml:"name,omitempty"`
	Content string `json:"content" yaml:"content"`
	// SceneNumber is the number written at the end of a scene heading
	// ("INT. KITCHEN - DAY #12A#" has "12A"), empty for any other element
	// and for a heading with no number. Content keeps the heading as
	// written, number included.
	SceneNumber string `json:"scene_number,omitempty" yaml:"scene_number,omitempty"`
}

// BoneyardText returns the text inside a boneyard element's content, without
// the /* and */ delimiters and trimmed. Content that is not a boneyard is
// returned unchanged.
//
//	fountain.BoneyardText("/* story: pov=Anna */") // "story: pov=Anna"
func BoneyardText(content string) string {
	c := strings.TrimSpace(content)
	if !strings.HasPrefix(c, "/*") || !strings.HasSuffix(c, "*/") || len(c) < 4 {
		return content
	}
	return strings.TrimSpace(c[2 : len(c)-2])
}

// PlainContent returns the element's content without the Fountain forcing
// markers that Content keeps: "!" on Action, "@" on Character, "~" on
// Lyric, "." on a Scene Heading (not an ellipsis), ">" on a Transition, and
// ">" and "<" on centered text. Other content is returned unchanged.
// Converters use it so only the text reaches other formats.
//
//	(&fountain.Element{Type: fountain.CenterAlignment, Content: "> THE END <"}).PlainContent() // "THE END"
func (element *Element) PlainContent() string {
	lines := strings.Split(element.Content, "\n")
	for i, line := range lines {
		lines[i] = plainLine(element.Type, line)
	}
	return strings.Join(lines, "\n")
}

// plainLine removes the forcing marker from one line of an element.
func plainLine(elementType int, line string) string {
	trimmed := strings.TrimSpace(line)
	switch {
	case elementType == ActionType && strings.HasPrefix(trimmed, "!"),
		elementType == CharacterType && strings.HasPrefix(trimmed, "@"),
		elementType == LyricType && strings.HasPrefix(trimmed, "~"),
		elementType == SceneHeadingType && reForcedScene.MatchString(trimmed):
		return strings.Replace(line, trimmed[:1], "", 1)
	case (elementType == TransitionType || elementType == CenterAlignment) && strings.HasPrefix(trimmed, ">"):
		return strings.TrimSpace(strings.TrimSuffix(trimmed[1:], "<"))
	}
	return line
}

func typeName(t int) string {
	switch t {
	case PageFeed:
		return "Page Feed"
	case GeneralTextType:
		return "General Text"
	case EmptyType:
		return "Empty"
	case TitlePageType:
		return "Title Page"
	case TransitionType:
		return "Transition"
	case SceneHeadingType:
		return "Scene Heading"
	case ActionType:
		return "Action"
	case CharacterType:
		return "Character"
	case DialogueType:
		return "Dialogue"
	case ParentheticalType:
		return "Parenthetical"
	case LyricType:
		return "Lyric"
	case NoteType:
		return "Note"
	case BoneyardType:
		return "Boneyard"
	case UnderlineStyle:
		return "Underline"
	case ItalicStyle:
		return "Italic"
	case BoldStyle:
		return "Bold"
	case AllCapsStyle:
		return "AllCaps"
	case Strikethrough:
		return "Strikethrough"
	case CenterAlignment:
		return "Center"
	case LeftAlignment:
		return "Left"
	case RightAlignment:
		return "Right"
	case SectionType:
		return "Section"
	case SynopsisType:
		return "Synopsis"
	}
	return ""
}

// TypeName returns the string describing the type of Fountain Element.
func (element *Element) TypeName() string {
	return typeName(element.Type)
}

// CharacterName takes an element of type Character and trims spaces,
// removes parenthetical (e.g. `(O.S.)`) and returns a string
// of the character name(s). NOTE: characters in the form of "JANE AND JOE"
// will be returned as "JANE AND JOE".
func CharacterName(element *Element) string {
	characters := []string{}
	if element.Type == CharacterType {
		content := strings.TrimSpace(element.Content)
		if !(strings.HasPrefix(content, `"`) && strings.HasSuffix(content, `"`)) {
			contentParts := strings.Split(element.Content, " ")
			for _, content := range contentParts {
				content = strings.TrimSpace(content)
				// If not a parenthetical or concatentation record as
				// character name.
				if !((content == "") || (strings.HasPrefix(content, "(") && strings.HasSuffix(content, ")"))) {
					// skip content
					if strings.HasSuffix(content, `'s`) {
						content = strings.TrimSuffix(content, `'s`)
					}
					if strings.HasSuffix(content, `'S`) {
						content = strings.TrimSuffix(content, `'S`)
					}
					characters = append(characters, content)
				}
			}
		}
	}
	if len(characters) > 1 && strings.Compare(strings.ToUpper(characters[len(characters)-1]), "VOICE") == 0 {
		// Drop the trailing "VOICE"
		characters = characters[0 : len(characters)-1]
	}
	return strings.Join(characters, " ")
}

// wordWrap will try to break line at a suitable place if they are equal or
// longer than width.
func wordWrap(line string, width int) string {
	if len(line) <= width {
		return line
	}
	buf := []string{}
	words := strings.Split(line, " ")
	l := 0
	for _, word := range words {
		if l+len(word) < width {
			if len(buf) > 0 {
				buf = append(buf, " ", word)
				l += len(word) + 1
			} else {
				buf = append(buf, word)
				l += len(word)
			}
		} else {
			buf = append(buf, "\n", word)
			l = 0
		}
	}
	return strings.Join(buf, "") + "\n"
}

// blockWrap will add left/right padding and wrap the text in the block
func blockWrap(line, padding string, width int) string {
	// NOTE: We need to adjust width to reflect padding on right
	width = width - len(padding)
	if len(padding)+len(line) <= width {
		return padding + line
	}
	buf := []string{}
	words := strings.Split(line, " ")
	l := 0
	for _, word := range words {
		if l+len(word) < width {
			if len(buf) > 0 {
				buf = append(buf, " ", word)
				l += len(word) + 1
			} else {
				buf = append(buf, padding, word)
				l += len(padding) + len(word)
			}
		} else {
			buf = append(buf, "\n", padding, word)
			l = len(padding) + len(word)
		}
	}
	return strings.Join(buf, "") + "\n"
}

// centerAlignText center align text given a line and width
func centerAlignText(line string, width int) string {
	if len(line) >= width {
		return line
	}
	padLength := (width - len(line)) / 2
	return strings.Repeat(" ", padLength) + line
}

func leftAlignText(line string, width int) string {
	src := []string{}
	if strings.Contains(line, "\n") == false {
		return strings.TrimSpace(line)
	}
	lines := strings.Split(line, "\n")
	for _, line := range lines {
		src = append(src, strings.TrimSpace(line))
	}
	return strings.Join(src, "\n")
}

func rightAlignText(line string, width int) string {
	src := []string{}
	if strings.Contains(line, "\n") == false {
		line = strings.TrimSpace(line)
		l := len(line)
		if l >= width {
			return line
		}
		return strings.Repeat(" ", width-l) + line
	}
	lines := strings.Split(line, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		l := len(line)
		if l >= width {
			src = append(src, line)
		} else {
			src = append(src, strings.Repeat(" ", width-l), line)
		}

	}
	return strings.Join(src, "\n")
}

// String() considers elem.Type and formatting output as string
func (element *Element) String() string {
	switch element.Type {
	case TitlePageType:
		if !strings.Contains(element.Content, "\n") {
			return element.Name + ": " + strings.TrimSpace(element.Content)
		}
		// A value of several lines goes under its key, indented.
		lines := strings.Split(cleanValue(element.Content), "\n")
		for i, line := range lines {
			if line != "" {
				lines[i] = "\t" + line
			}
		}
		return element.Name + ":\n" + strings.Join(lines, "\n")
	case SceneHeadingType:
		return strings.ToUpper(strings.TrimSpace(element.Content))
	case ActionType:
		return wordWrap(element.Content, MaxWidth)
	case CharacterType:
		return strings.Repeat("    ", 4) + strings.ToUpper(strings.TrimSpace(element.Content))
	case ParentheticalType:
		return strings.Repeat("    ", 3) + strings.TrimSpace(element.Content)
	case DialogueType:
		return blockWrap(element.Content, strings.Repeat("    ", 2), MaxWidth)
	case TransitionType:
		s := strings.TrimSpace(element.Content)
		if strings.HasSuffix(s, ".") || strings.HasSuffix(s, "IN:") {
			return leftAlignText(s, MaxWidth)
		}
		if strings.HasPrefix(s, ">") && strings.HasSuffix(s, "<") {
			return centerAlignText(strings.ToUpper(element.Content), MaxWidth)
		}
		return rightAlignText(strings.ToUpper(element.Content), MaxWidth)
	case CenterAlignment:
		return centerAlignText(element.Content, MaxWidth)
	case LeftAlignment:
		return leftAlignText(element.Content, MaxWidth)
	case RightAlignment:
		return rightAlignText(element.Content, MaxWidth)
	case NoteType:
		if ShowNotes {
			return element.Content
		}
		return ""
	case SectionType:
		if ShowSection {
			return element.Content
		}
		return ""
	case SynopsisType:
		if ShowSynopsis {
			return element.Content
		}
		return ""
	case PageFeed:
		return "\f"
	default:
		return element.Content
	}
}

// createElement assembles an HTML element with provided classs and content
func createElement(elem string, classes []string, content string) string {
	if len(classes) > 0 {
		if elem == "hr" || elem == "p" {
			return fmt.Sprintf("<%s class=%q>\n", elem, strings.Join(classes, " "))

		}
		return fmt.Sprintf("<%s class=%q>%s</%s>\n", elem, strings.Join(classes, " "), content, elem)

	}
	if elem == "hr" || elem == "p" {
		return fmt.Sprintf("<%s>", elem)
	}
	return fmt.Sprintf("<%s>%s</%s>\n", elem, content, elem)
}

// ToHTML considers elem.Type and formatting output
func (element *Element) ToHTML() string {
	switch element.Type {
	case TitlePageType:
		switch strings.ToLower(element.Name) {
		case "title":
			return createElement("div", []string{"title"}, element.Content)
		case "author":
			return createElement("div", []string{"author"}, element.Content)
		case "draft date":
			return createElement("div", []string{"draft-date"}, element.Content)
		case "date":
			return createElement("div", []string{"draft-date"}, element.Content)
		case "copyright":
			return createElement("div", []string{"copyright"}, element.Content)
		case "contact":
			return createElement("div", []string{"contact"}, element.Content)
		default:
			return createElement("div", []string{"general-text"}, element.Content)
		}
	case SceneHeadingType:
		return createElement("div", []string{"scene-heading"}, strings.ToUpper(strings.TrimSpace(element.PlainContent())))
	case ActionType:
		return createElement("div", []string{"action"}, element.PlainContent())
	case CharacterType:
		return createElement("div", []string{"character"}, strings.ToUpper(strings.TrimSpace(element.PlainContent())))
	case ParentheticalType:
		return createElement("div", []string{"parenthetical"}, strings.TrimSpace(element.Content))
	case DialogueType:
		return createElement("div", []string{"dialogue"}, element.Content)
	case TransitionType:
		s := strings.TrimSpace(element.Content)
		if strings.HasPrefix(s, ">") {
			return createElement("div", []string{"transition", "right-align"}, element.PlainContent())
		}
		if strings.HasSuffix(s, ".") || strings.HasSuffix(s, "IN:") {
			return createElement("div", []string{"transition", "left-align"}, s)
		}
		return createElement("div", []string{"transition", "right-align"}, strings.ToUpper(element.Content))
	case CenterAlignment:
		return createElement("div", []string{"centered"}, element.PlainContent())
	case LeftAlignment:
		return createElement("div", []string{"left-align"}, element.Content)
	case RightAlignment:
		return createElement("div", []string{"right-align"}, element.Content)
	case BoneyardType:
		if !ShowBoneyard {
			return ""
		}
		return createElement("div", []string{"boneyard"}, element.Content)
	case PageFeed:
		return createElement("hr", []string{"page-feed"}, "")
	default:
		return createElement("div", []string{strings.ToLower(strings.Replace(typeName(element.Type), " ", "-", -1))}, element.PlainContent())
	}
}

// String return a Fountain formatted document as a string
func (doc *Fountain) String() string {
	var s string
	src := []string{}
	if doc.TitlePage != nil {
		for _, elem := range doc.TitlePage {
			s = elem.String()
			src = append(src, s)
		}
		// One blank line closes the title page.
		src = append(src, "")
	}
	if doc.Elements != nil {
		for _, elem := range doc.Elements {
			switch elem.Type {
			case NoteType:
				if ShowNotes {
					src = append(src, elem.Content)
				}
			case SectionType:
				if ShowSection {
					src = append(src, elem.Content)
				}
			case SynopsisType:
				if ShowSynopsis {
					src = append(src, elem.Content)
				}
			default:
				s = elem.String()
				src = append(src, s)
			}
		}
	}
	return strings.Join(src, "\n")
}

// titleKeys are the keys that let the title page carry on past a blank
// line. Any key can appear before the first blank line.
var titleKeys = map[string]bool{
	"title": true, "credit": true, "author": true, "authors": true,
	"source": true, "notes": true, "draft date": true, "date": true,
	"contact": true, "copyright": true, "revision": true, "story by": true,
	"format": true,
}

// isTitleKeyLine is true for a "Key: value" line that can belong to a
// title page. "CUT TO:" and "FADE IN:" have no value and are not keys.
func isTitleKeyLine(line string) bool {
	if !reTitleKey.MatchString(line) || isSceneHeading(line, EmptyType) {
		return false
	}
	_, value, _ := strings.Cut(line, ":")
	return strings.TrimSpace(value) != "" || !isTransition(line, EmptyType)
}

// isIndented is true for a line that continues a title page value.
func isIndented(line string) bool {
	return strings.TrimSpace(line) != "" && (line[0] == ' ' || line[0] == '\t')
}

// endsTitlePage is true for an unindented line that starts the script even
// without the blank line the title page should end with.
func endsTitlePage(line string) bool {
	for _, prefix := range []string{"===", "/*", "[[", "#", "=", "!", "@", "~", ".", ">"} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return isSceneHeading(line, EmptyType) || isTransition(line, EmptyType)
}

// nextText returns the index of the first line at or after i that is not
// blank, or len(lines).
func nextText(lines []string, i int) int {
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	return i
}

// cleanValue trims each line of a title page value and drops the blank
// lines before and after it.
func cleanValue(value string) string {
	lines := strings.Split(value, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// parseTitlePage reads the title page at the start of lines. It returns the
// title page fields and the index of the first line of the script, after the
// blank lines that close the title page. A script that does not open with a
// "Key:" line has no title page. Leading blank lines are skipped.
//
// A blank line ends the title page unless the next text is indented or is
// one of the titleKeys.
func parseTitlePage(lines []string) ([]*Element, int) {
	i := nextText(lines, 0)
	if i == len(lines) || !isTitleKeyLine(lines[i]) {
		// No title page: the script starts at its first text.
		return nil, i
	}
	var fields []*Element
	for i < len(lines) {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
			j := nextText(lines, i)
			if j == len(lines) {
				return fields, j
			}
			key, _, _ := strings.Cut(lines[j], ":")
			switch {
			case isIndented(lines[j]):
				last := fields[len(fields)-1]
				last.Content += strings.Repeat("\n", j-i)
			case !(isTitleKeyLine(lines[j]) && titleKeys[strings.ToLower(key)]):
				return fields, j
			}
			i = j
			continue
		case !isIndented(line) && isTitleKeyLine(line):
			key, value, _ := strings.Cut(line, ":")
			fields = append(fields, &Element{Type: TitlePageType, Name: key, Content: value})
		case !isIndented(line) && endsTitlePage(line):
			return fields, i
		default:
			last := fields[len(fields)-1]
			last.Content += "\n" + line
		}
		i++
	}
	return fields, i
}

// isEmpty evaluates the current line to see if we're an "empty" line or still in title page.
func isEmpty(line string, prevType int) bool {
	if prevType == TitlePageType {
		return false
	}
	if len(strings.TrimSpace(line)) == 0 {
		return true
	}
	return false
}

// isCenterAlignment evaluates the current line to see if it is a Center Alignment type
func isCenterAlignment(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, ">") && strings.HasSuffix(line, "<") {
		return true
	}
	return false
}

// isSceneHeading evaluates a line and return true if it looks like a scene heading or false otherwise.
// A heading that opens with INT, EXT, EST or I/E can not follow a line of
// script text without a blank line between them.
func isSceneHeading(line string, prevType int) bool {
	line = strings.ToUpper(strings.TrimSpace(line))
	switch {
	case strings.HasPrefix(line, "!"):
		// This line must be action
		return false
	case strings.HasPrefix(line, "."):
		return reForcedScene.MatchString(line)
	case reSceneNo.MatchString(line):
		return true
	case reScenePrefix.MatchString(line):
		switch prevType {
		case ActionType, CharacterType, DialogueType, ParentheticalType, LyricType, GeneralTextType:
			return false
		}
		return true
	case strings.Compare(line, "FADE IN:") == 0:
		return true
	case strings.Compare(line, "THE END.") == 0:
		return true
	case strings.Compare(line, "THE END") == 0:
		return true
	case strings.Compare(line, "LA FIN.") == 0:
		return true
	case strings.Compare(line, "LA FIN") == 0:
		return true
	default:
		return false
	}
}

// IsSceneHeading reports whether line, after a blank line, is read as a
// Scene Heading. Writers of Fountain use it to decide when a heading needs
// the forcing ".".
//
//	fountain.IsSceneHeading("INT. LAB - DAY") // true
//	fountain.IsSceneHeading("ROAD")           // false
func IsSceneHeading(line string) bool {
	return isSceneHeading(line, EmptyType)
}

func isEndOfScript(element *Element) bool {
	if element.Type == SceneHeadingType {
		line := strings.ToUpper(strings.TrimSpace(element.Content))
		switch {
		case strings.Compare(line, "THE END.") == 0:
			return true
		case strings.Compare(line, "THE END") == 0:
			return true
		case strings.Compare(line, "LA FIN.") == 0:
			return true
		case strings.Compare(line, "LA FIN") == 0:
			return true
		}
	}
	return false
}

// isAction evaluates a line and returns true if it look like an action paragraph or false otherwise
func isAction(line string, prevType int) bool {
	// FIXME: isAction will have a empty element before and after, the
	// last non-empty element should be a schene heading or dialog
	if strings.HasPrefix(line, "!") {
		return true
	}
	if len(strings.TrimSpace(line)) == 0 {
		return false
	}
	if isSceneHeading(line, prevType) == false && isCharacter(line, prevType) == false && isDialogue(line, prevType) == false && isParenthetical(line, prevType) == false {
		return true
	}
	return false
}

// isCharacter evaluates a prev, current and next lines and returns true if it looks like a Character or false otherwise
//
// FIXME: to really know that this is a character line we need
// to know the "next" element type, per definition at
// https://fountain.io/syntax#section-character which states next element
// cannot be an empty line.
func isCharacter(line string, prevType int) bool {
	if strings.HasPrefix(line, "@") {
		return true
	}
	if strings.TrimSpace(line) != "" && line == strings.ToUpper(line) && prevType == EmptyType && (isParenthetical(line, prevType) == false) {
		// NOTE: Per https://fountain.io/syntax#section-character
		// The next line should not be empty
		content := strings.ToUpper(strings.TrimSpace(line))
		// FIXME: Issue #2 show that I'm picking up non-character
		// elements as character elements. The upper case test is
		// not sufficient. The directives like `(O.S.)` should be
		// trimmed from the name when evaluating name.

		// If quotes are present then they are not a name.
		if strings.HasPrefix(content, `"`) && strings.HasSuffix(content, `"`) {
			return false
		}
		// Since we don't know if the next element is empty, we try to
		// infer from current element content.
		if strings.Contains(content, "--") ||
			strings.HasPrefix(content, "INT.") ||
			strings.HasPrefix(content, "EXT.") ||
			strings.HasSuffix(content, "ANGLE") ||
			strings.HasSuffix(content, "SHOT") ||
			strings.HasSuffix(content, "P.O.V.") ||
			strings.HasSuffix(content, ":") {
			return false
		}
		return true
	}
	return false
}

// isParenthetical evaluates a prevType and current line
// and returns true if it looks like a Character or false otherwise
func isParenthetical(line string, prevType int) bool {
	if strings.HasPrefix(line, "(") && strings.Contains(line, ")") {
		return true
	}
	return false
}

// isDialogue evaluates a prev, current and next lines and returns true
// if it looks like a Character or false otherwise
func isDialogue(line string, prevType int) bool {
	if strings.TrimSpace(line) == "" {
		return false
	}
	switch prevType {
	case CharacterType:
		return true
	case ParentheticalType:
		return true
	default:
		return false
	}
}

// isTransition evaluates a line plus prev/next bool
func isTransition(line string, prevType int) bool {
	// NOTE: an explicit transition starts with a '>'
	if strings.HasPrefix(line, ">") == true {
		return true
	}
	if strings.HasSuffix(line, "TO:") || strings.HasSuffix(line, "IN:") {
		return true
	}
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "FADE TO") || strings.HasPrefix(line, ">") {
		return true
	}
	if strings.Contains(line, "THE END.") {
		return true
	}
	return false
}

// isForcedTransition is true for a line forced into a Transition with a
// leading ">". A line that also ends in "<" is centered text, not a
// Transition (https://fountain.io/syntax#transition, #centered-text).
func isForcedTransition(line string) bool {
	s := strings.TrimSpace(line)
	return strings.HasPrefix(s, ">") && !strings.HasSuffix(s, "<")
}

// isTransitionLine follows https://fountain.io/syntax#transition: a line
// forced with ">", or an upper case line ending in "TO:" that follows an
// empty line. The other half of the rule, an empty line after it, needs
// the next line, so Parse checks it once the elements are known. A line
// forced into Action ("!") or Character ("@") is not a Transition.
func isTransitionLine(line string, prevType int) bool {
	if isForcedTransition(line) {
		return true
	}
	s := strings.TrimSpace(line)
	if s == "" || prevType != EmptyType || strings.HasPrefix(s, "!") || strings.HasPrefix(s, "@") {
		return false
	}
	return s == strings.ToUpper(s) && strings.HasSuffix(s, "TO:")
}

// isLyric evaluates a line to see if it is a lyric.
func isLyric(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "~") == true && strings.HasSuffix(line, "~") == false {
		return true
	}
	return false
}

// isNote evaluates a line if it is a note
func isNote(line string, prevType int) bool {
	//NOTE: a note can span multiple LF but not empty lines
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
		return true
	}
	if isNoteStart(line, prevType) || isNoteEnd(line, prevType) {
		return true
	}
	return false
}

// isNoteStart evaluates a line if it is a start of a multiline note
func isNoteStart(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if prevType != NoteType && strings.HasPrefix(line, "[[") {
		return true
	}
	return false
}

// isNoteEnd evalutes a line if it is the end of a multiline note
func isNoteEnd(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if prevType == NoteType && strings.HasSuffix(line, "]]") {
		return true
	}
	return false
}

// isBoneyard evaluates if a line is commented out
func isBoneyard(line string, prevType int) bool {
	//NOTE: A comment can span multiple LF like in Go/C/Java
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "/*") && strings.HasSuffix(line, "*/") {
		return true
	}
	if isBoneyardStart(line, prevType) || isBoneyardEnd(line, prevType) {
		return true
	}
	return false
}

// isBoneyardStart evaluates if line is a start of a comment section
func isBoneyardStart(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if prevType != BoneyardType && strings.HasPrefix(line, "/*") {
		return true
	}
	return false
}

// isBoneyardEnd evaluates if line is the end of a comment section
func isBoneyardEnd(line string, prevType int) bool {
	line = strings.TrimSpace(line)
	if prevType == BoneyardType && strings.HasSuffix(line, "*/") {
		return true
	}
	return false
}

// isPageFeed
func isPageFeed(line string, prevType int) bool {
	if strings.Compare(strings.TrimSpace(line), "===") == 0 {
		return true
	}
	return false
}

// isSection (not normally displayed in output)
func isSection(line string, prevType int) bool {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return true
	}
	return false
}

// isSynopsis (not normally displayed in output)
func isSynopsis(line string, prevType int) bool {
	if strings.HasPrefix(strings.TrimSpace(line), "=") {
		return true
	}
	return false
}

// getLineType evaluates the current line considering previous line type
// and returns the current line type.
func getLineType(line string, prevType int) int {
	switch {
	case isPageFeed(line, prevType):
		return PageFeed
	case isSection(line, prevType):
		return SectionType
	case isSynopsis(line, prevType):
		return SynopsisType
	case isNote(line, prevType):
		return NoteType
	case isLyric(line, prevType):
		return LyricType
	case isSceneHeading(line, prevType):
		return SceneHeadingType
	// Transitions and centered text are tested before Action: isAction
	// accepts any line that is not a heading, character, dialogue or
	// parenthetical, so the cases after it see almost nothing.
	case isTransitionLine(line, prevType):
		return TransitionType
	case isCenterAlignment(line, prevType):
		return CenterAlignment
	case isAction(line, prevType):
		return ActionType
	case isTransition(line, prevType):
		return TransitionType
	case isCharacter(line, prevType):
		return CharacterType
	case isParenthetical(line, prevType):
		return ParentheticalType
	case isDialogue(line, prevType):
		return DialogueType
	case isBoneyard(line, prevType):
		return BoneyardType
	case isEmpty(line, prevType):
		return EmptyType
	case isCenterAlignment(line, prevType):
		return CenterAlignment
	default:
		return GeneralTextType
	}
}

// isSpeechType is true for the types a line inside a speech can be first
// read as and still belong to the speech. Lyrics, notes, comments and lines
// forced with a marker keep their own type.
func isSpeechType(t int) bool {
	switch t {
	case ActionType, DialogueType, ParentheticalType, CharacterType, GeneralTextType:
		return true
	}
	return false
}

// Parse takes []byte and returns a Fountain struct and error
func Parse(src []byte) (*Fountain, error) {
	document := new(Fountain)
	scanner := bufio.NewScanner(bytes.NewReader(src))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	scanErr := scanner.Err()
	titlePage, start := parseTitlePage(lines)
	for _, field := range titlePage {
		field.Content = cleanValue(field.Content)
	}
	document.TitlePage = titlePage
	// The start of the script counts as following a blank line.
	prevType := EmptyType
	foundEndOfScript := false
	inBoneyard := false
	// A speech opens with a character or parenthetical and runs to the next
	// blank line. openParen is set while a parenthetical has not closed.
	inSpeech, openParen := false, false
	for _, line := range lines[start:] {
		if !foundEndOfScript {
			currentType := getLineType(line, prevType)
			// A boneyard is recognised before any other rule: its first line
			// would otherwise read as Action, and the lines inside a
			// multi-line one as Character, Dialogue or Action.
			trimmed := strings.TrimSpace(line)
			switch {
			case inBoneyard:
				currentType = BoneyardType
				inBoneyard = !strings.Contains(trimmed, "*/")
			case strings.HasPrefix(trimmed, "/*"):
				currentType = BoneyardType
				inBoneyard = !strings.Contains(trimmed[2:], "*/")
			}
			switch {
			case inSpeech && trimmed == "" && len(line) >= 2:
				// An empty line inside a speech is written as two spaces.
				currentType = DialogueType
			case trimmed == "":
				inSpeech, openParen = false, false
			case inSpeech && isSpeechType(currentType) && !strings.HasPrefix(trimmed, "!") && !strings.HasPrefix(trimmed, "@"):
				if openParen || strings.HasPrefix(trimmed, "(") {
					currentType = ParentheticalType
					openParen = !strings.Contains(trimmed, ")")
				} else {
					currentType = DialogueType
				}
			case currentType == CharacterType:
				inSpeech = true
			case currentType == ParentheticalType:
				inSpeech = true
				openParen = !strings.Contains(trimmed, ")")
			}
			// If we haven't changed types we don't need to create
			// a new element.
			if prevType == currentType && len(document.Elements) > 0 {
				elem := document.Elements[len(document.Elements)-1]
				elem.Name = typeName(elem.Type)
				elem.Content = elem.Content + "\n" + line
			} else {
				element := new(Element)
				element.Type = currentType
				element.Name = typeName(element.Type)
				element.Content = line
				document.Elements = append(document.Elements, element)
				if element.Type == SceneHeadingType {
					if m := reSceneNumber.FindStringSubmatch(line); m != nil {
						element.SceneNumber = m[1]
					}
					foundEndOfScript = isEndOfScript(element)
				}
			}
			prevType = currentType
		} else {
			element := new(Element)
			element.Type = GeneralTextType
			element.Name = typeName(element.Type)
			element.Content = line
			document.Elements = append(document.Elements, element)
		}
	}
	if scanErr != nil {
		return document, scanErr
	}
	// A Transition that is not forced must be followed by an empty line
	// (or end the script). One that is not is Action, joined to the
	// Action that follows it, as it was read before transitions were
	// recognised.
	if len(document.Elements) > 1 {
		kept := make([]*Element, 0, len(document.Elements))
		for i := 0; i < len(document.Elements); i++ {
			elem := document.Elements[i]
			if elem.Type == TransitionType && !isForcedTransition(elem.Content) &&
				i+1 < len(document.Elements) && document.Elements[i+1].Type != EmptyType {
				next := document.Elements[i+1]
				if next.Type == ActionType {
					next.Content = elem.Content + "\n" + next.Content
					continue
				}
				elem.Type = ActionType
				elem.Name = typeName(ActionType)
			}
			kept = append(kept, elem)
		}
		document.Elements = kept
	}
	// NOTE: Character name lines required look ahead.
	// I need to cleanup miss identified Character elements by
	// applying dialaog is next element rule.
	lastElement := len(document.Elements) - 1
	prevElementType := EmptyType
	for i, element := range document.Elements {
		// Have we identified the character type correctly?
		if element.Type == CharacterType {
			if prevElementType == EmptyType {
				if i < lastElement {
					nextElementType := document.Elements[i+1].Type
					if !(nextElementType == DialogueType || nextElementType == ParentheticalType) {
						// An all capitals line with no dialogue is Action.
						element.Type = ActionType
						element.Name = typeName(element.Type)
					}
				}
				// NOTE: Character must be followed by dialog or
				// parenthetical but the last element has been identified
				// as a character element, what should this element be?
				// We may just have an imcomplete script.
			}
		}
		// If we're at the end of the script then we zero more characters.
		if element.Type == SceneHeadingType && isEndOfScript(element) {
			break
		}
		prevElementType = element.Type
	}
	return document, nil
}

// ParseFile takes a filename and returns a Fountain struct and error
func ParseFile(fname string) (*Fountain, error) {
	src, err := ioutil.ReadFile(fname)
	if err != nil {
		return nil, err
	}
	return Parse(src)
}

// ToHTML converts a Fountain document based on the Options prvided.
// @param opt *Options a populate struct of options this package supports
// @return string of HTML
func (doc *Fountain) ToHTML() string {
	var err error
	out := []string{}
	// Handle Opening .AsHTMLPage
	src := ""
	if AsHTMLPage {
		if LinkCSS {
			src, err = getCSSLink()
			if err != nil {
				fmt.Fprintf(os.Stderr, "WARNING: %s\n", err)
			}
		}
		if InlineCSS {
			src, err = getCSS()
			if err != nil {
				fmt.Fprintf(os.Stderr, "WARNING: %s, using default CSS\n", err)
				// Fallback to default CSS after printing warning.
				src = createElement("style", []string{}, SourceCSS)
			}
		}
		if !LinkCSS && !InlineCSS {
			src = ""
		}
		out = append(out, fmt.Sprintf(`<!DOCTYPE html>
<html>
	<head>
%s
	</head>
	<body>
`, src), fmt.Sprintf("<section class=%q>\n", "fountain"))
	} else {
		if LinkCSS {
			src, err = getCSSLink()
			if err != nil {
				fmt.Fprintf(os.Stderr, "WARNING: %s\n", err)
			}
			out = append(out, src)
		}
		if InlineCSS {
			src, err = getCSS()
			if err != nil {
				log.Printf("%s", err)
			} else {
				out = append(out, src)
			}
		}
		out = append(out, fmt.Sprintf("<section class=%q>\n", "fountain"))
	}
	if doc.TitlePage != nil {
		out = append(out, `<section class="title-page">
`)
		for _, elem := range doc.TitlePage {
			out = append(out, elem.ToHTML())
		}
		out = append(out, `</section>
`)
	}
	if doc.Elements != nil {
		out = append(out, `<section class="script">
`)
		for _, elem := range doc.Elements {
			out = append(out, elem.ToHTML())
		}
		out = append(out, `</section>
`)
	}

	// Handle Closing .AsHTMLPage
	if AsHTMLPage {
		out = append(out, `</section>
	</body>
</html>
`)
	} else {
		out = append(out, fmt.Sprintf(`</section>`))
	}
	return strings.Join(out, "")
}

// ToJSON renders a Fountain type documents into a JSON
// serialized data structure.
func (doc *Fountain) ToJSON() ([]byte, error) {
	if PrettyPrint {
		return json.MarshalIndent(doc, "", "    ")
	}
	return json.Marshal(doc)
}

// ToYAML renders a Fountain type document into a YAML serialized data structure.
func (doc *Fountain) ToYAML() ([]byte, error) {
	buf := new(bytes.Buffer)
	encoder := yaml.NewEncoder(buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(doc); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Run takes a byte split and returns an HTML fragment appropriate
// to use as a Scrippet with John Augusts' CSS
// https://fountain.io/_css/scrippets.css
func Run(input []byte) ([]byte, error) {
	var (
		out []byte
	)
	doc, err := Parse(input)
	if err != nil {
		out = append(out, input...)
	} else {
		out = append(out, []byte(doc.ToHTML())...)
	}
	return out, err
}
