// Package templatemethod demonstrates the Template Method pattern
//
// CHARACTERISTICS:
// - Defines skeleton of algorithm in a method
// - Defers some steps to subclasses/implementations
// - Lets subclasses redefine certain steps without changing structure
//
// PURPOSE:
// Use Template Method when:
// - You want to implement invariant parts of algorithm once
// - Common behavior among subclasses should be factored and localized
// - You want to control subclass extensions at specific points
//
// BENEFITS:
// - Code reuse (common algorithm in one place)
// - Inversion of control ("Hollywood Principle")
// - Provides hooks for extension
// - Enforces algorithmic structure
//
// Reference: http.Handler.ServeHTTP pattern
// Real-world examples: Data parsers, test frameworks, workflow enginesmeworks, web scrapers
package templatemethod

import (
	"fmt"
	"strings"
)

// === Example 1: Data Parser (similar to hash.Hash pattern) ===

// DataParser defines the template method
type DataParser interface {
	Parse(data string) string
	// Template method
	Process(data string) string

	// Primitive operations to override
	validate(data string) bool
	extract(data string) string
	transform(data string) string
}

// BaseParser provides the template method implementation
type BaseParser struct {
	parser DataParser
}

func (p *BaseParser) Process(data string) string {
	if !p.parser.validate(data) {
		return "Error: Invalid data"
	}

	extracted := p.parser.extract(data)
	transformed := p.parser.transform(extracted)

	return transformed
}

// CSVParser concrete implementation
type CSVParser struct {
	BaseParser
}

func NewCSVParser() *CSVParser {
	parser := &CSVParser{}
	parser.BaseParser.parser = parser
	return parser
}

func (p *CSVParser) validate(data string) bool {
	return len(data) > 0 && strings.Contains(data, ",")
}

func (p *CSVParser) extract(data string) string {
	return data
}

func (p *CSVParser) transform(data string) string {
	fields := strings.Split(data, ",")
	return fmt.Sprintf("CSV: %d fields", len(fields))
}

func (p *CSVParser) Parse(data string) string {
	return data
}

func (p *CSVParser) Process(data string) string {
	return p.BaseParser.Process(data)
}

// JSONParser concrete implementation
type JSONParser struct {
	BaseParser
}

func NewJSONParser() *JSONParser {
	parser := &JSONParser{}
	parser.BaseParser.parser = parser
	return parser
}

func (p *JSONParser) validate(data string) bool {
	return strings.HasPrefix(data, "{") && strings.HasSuffix(data, "}")
}

func (p *JSONParser) extract(data string) string {
	return strings.Trim(data, "{}")
}

func (p *JSONParser) transform(data string) string {
	return fmt.Sprintf("JSON: %s", data)
}

func (p *JSONParser) Parse(data string) string {
	return data
}

func (p *JSONParser) Process(data string) string {
	return p.BaseParser.Process(data)
}

// === Example 2: Beverage Maker (Classic GoF example) ===

// BeverageMaker defines the template
type BeverageMaker interface {
	// Template method
	MakeBeverage() string

	// Steps to override
	boilWater() string
	brew() string
	pourInCup() string
	addCondiments() string
}

// baseBeverage provides common implementation
type baseBeverage struct {
	maker BeverageMaker
}

func (b *baseBeverage) MakeBeverage() string {
	steps := []string{
		b.maker.boilWater(),
		b.maker.brew(),
		b.maker.pourInCup(),
		b.maker.addCondiments(),
	}
	return strings.Join(steps, "\n")
}

// Tea concrete implementation
type Tea struct {
	baseBeverage
}

func NewTea() *Tea {
	tea := &Tea{}
	tea.baseBeverage.maker = tea
	return tea
}

func (t *Tea) boilWater() string {
	return "Boiling water"
}

func (t *Tea) brew() string {
	return "Steeping the tea"
}

func (t *Tea) pourInCup() string {
	return "Pouring into cup"
}

func (t *Tea) addCondiments() string {
	return "Adding lemon"
}

func (t *Tea) MakeBeverage() string {
	return t.baseBeverage.MakeBeverage()
}

// Coffee concrete implementation
type Coffee struct {
	baseBeverage
}

func NewCoffee() *Coffee {
	coffee := &Coffee{}
	coffee.baseBeverage.maker = coffee
	return coffee
}

func (c *Coffee) boilWater() string {
	return "Boiling water"
}

func (c *Coffee) brew() string {
	return "Dripping coffee through filter"
}

func (c *Coffee) pourInCup() string {
	return "Pouring into cup"
}

func (c *Coffee) addCondiments() string {
	return "Adding sugar and milk"
}

func (c *Coffee) MakeBeverage() string {
	return c.baseBeverage.MakeBeverage()
}

// === Example 3: Report Generator ===

// ReportGenerator template
type ReportGenerator interface {
	Generate() string
	getHeader() string
	getBody() string
	getFooter() string
}

// BaseReport provides template method
type BaseReport struct {
	generator ReportGenerator
}

func (r *BaseReport) Generate() string {
	return r.generator.getHeader() + "\n" +
		r.generator.getBody() + "\n" +
		r.generator.getFooter()
}

// PDFReport concrete implementation
type PDFReport struct {
	BaseReport
	title   string
	content string
}

func NewPDFReport(title, content string) *PDFReport {
	report := &PDFReport{title: title, content: content}
	report.BaseReport.generator = report
	return report
}

func (r *PDFReport) getHeader() string {
	return fmt.Sprintf("[PDF Header] %s", r.title)
}

func (r *PDFReport) getBody() string {
	return fmt.Sprintf("[PDF Body] %s", r.content)
}

func (r *PDFReport) getFooter() string {
	return "[PDF Footer] Page 1"
}

func (r *PDFReport) Generate() string {
	return r.BaseReport.Generate()
}

// HTMLReport concrete implementation
type HTMLReport struct {
	BaseReport
	title   string
	content string
}

func NewHTMLReport(title, content string) *HTMLReport {
	report := &HTMLReport{title: title, content: content}
	report.BaseReport.generator = report
	return report
}

func (r *HTMLReport) getHeader() string {
	return fmt.Sprintf("<html><head><title>%s</title></head><body>", r.title)
}

func (r *HTMLReport) getBody() string {
	return fmt.Sprintf("<p>%s</p>", r.content)
}

func (r *HTMLReport) getFooter() string {
	return "</body></html>"
}

func (r *HTMLReport) Generate() string {
	return r.BaseReport.Generate()
}

// === Example 4: Game AI (like Go's TestMain pattern) ===

// GameAI template
type GameAI interface {
	TakeTurn() string
	collectInfo() string
	makeDecision() string
	executeAction() string
}

// BaseAI provides template
type BaseAI struct {
	ai GameAI
}

func (a *BaseAI) TakeTurn() string {
	info := a.ai.collectInfo()
	decision := a.ai.makeDecision()
	action := a.ai.executeAction()
	return fmt.Sprintf("%s -> %s -> %s", info, decision, action)
}

// AggressiveAI concrete implementation
type AggressiveAI struct {
	BaseAI
}

func NewAggressiveAI() *AggressiveAI {
	ai := &AggressiveAI{}
	ai.BaseAI.ai = ai
	return ai
}

func (a *AggressiveAI) collectInfo() string {
	return "Scan for enemies"
}

func (a *AggressiveAI) makeDecision() string {
	return "Attack nearest enemy"
}

func (a *AggressiveAI) executeAction() string {
	return "Fire weapons"
}

func (a *AggressiveAI) TakeTurn() string {
	return a.BaseAI.TakeTurn()
}

// DefensiveAI concrete implementation
type DefensiveAI struct {
	BaseAI
}

func NewDefensiveAI() *DefensiveAI {
	ai := &DefensiveAI{}
	ai.BaseAI.ai = ai
	return ai
}

func (a *DefensiveAI) collectInfo() string {
	return "Check health status"
}

func (a *DefensiveAI) makeDecision() string {
	return "Find cover"
}

func (a *DefensiveAI) executeAction() string {
	return "Move to safe position"
}

func (a *DefensiveAI) TakeTurn() string {
	return a.BaseAI.TakeTurn()
}
