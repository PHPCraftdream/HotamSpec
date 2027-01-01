// Package hotamspec records what a test proves, so the engine can write the
// requirement's text from it.
//
// This file is copied into a domain's spec/hotamspec/ by `hotam init-project`,
// `hotam vendor-recorder` and `hotam upgrade`. Do not edit the copy:
// check_recorder_current compares it with the engine's own source
// (internal/recorder/canon).
//
// The usual form is one line about one documented method:
//
//	// Birth year
//	func (h Human) BirthYear() BirthYear { return h.Born }
//
//	hotamspec.Fact(t, Init().BirthYear, BirthYear(1987)) // "Birth year — 1987."
//	hotamspec.Holds(t, book.CanBeBorrowed)               // a yes/no rule
//	hotamspec.Holds(t, lent.CanBeBorrowed, hotamspec.Expect(false))
//
// WithCase turns such a line into one example of a rule, WithInput shows what
// went in, WithTolerance compares floats, WithContext names what was tested.
//
// A story of several steps is a scenario:
//
//	s := hotamspec.NewScenario(t, "R-happy-path-final-state", "An order is paid and shipped")
//	s.Given("a created order", "total_cents", order.TotalCents())
//	err := order.Pay()
//	s.When("the customer pays")
//	s.Then("payment is accepted", err == nil)
//	s.Eq("order state", order.State, Paid)
//	s.Value("charged_cents", order.ChargedCents)
//
// Under a plain `go test` these calls are ordinary assertions and nothing is
// written. The engine sets HOTAM_RECORD_DIR when it needs the record; the
// result of the test is the same either way.
//
// The record is deterministic: values are rendered canonically, key/value pairs
// keep their order, and no time, random number or pointer address enters it.
package hotamspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

// T is the minimal subset of *testing.T the Scenario needs. Scenario is
// constructed with a real *testing.T in every real test; this interface
// exists only so this package's OWN tests can substitute a fake recorder
// without depending on testing.T's full surface, and so a future non-testing
// driver (unlikely, but not foreclosed) is not structurally prevented.
//
// recordT is an OPTIONAL extension T may additionally satisfy: a real
// *testing.T always does (Cleanup/Name/Failed are all part of its real
// surface), so record-mode (see NewScenario's env-gated Cleanup below) works
// unconditionally for genuine tests. This package's own fakeT double
// (hotamspec_test.go) does NOT implement recordT, which is deliberate: this
// package's own unit tests exercise the Given/When/Then/Value mechanism
// directly via Steps(), never through the env-gated artifact writer, so they
// have no need to fake Cleanup/Name/Failed too.
type T interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// recordT is the extra surface NewScenario needs ONLY to support record-mode
// (writing a canonical JSON artifact when HOTAM_RECORD_DIR is set). Declared
// as a separate, optional interface -- checked via a type assertion in
// NewScenario, never required by T itself -- so record-mode support layers
// cleanly on top of the pre-existing plain-assert contract instead of
// widening what every caller (including this package's own fakeT-based
// tests) must implement.
type recordT interface {
	T
	Cleanup(func())
	Name() string
	Failed() bool
}

// StepKind classifies one recorded Step.
type StepKind string

const (
	// StepGiven records a precondition: a fact about the world the scenario
	// starts from, with zero or more supporting key/value facts.
	StepGiven StepKind = "given"
	// StepWhen records the action under test: the one thing the scenario
	// does that the Then steps judge.
	StepWhen StepKind = "when"
	// StepThen records an assertion: a claim that must hold, judged via the
	// underlying *testing.T exactly like a hand-written t.Errorf/t.Fatalf
	// would (see Then's doc comment for the pass/fail contract).
	StepThen StepKind = "then"
	// StepValue records a bare fact captured for narration (e.g. an
	// intermediate value worth showing in the generated prose) without
	// itself asserting anything.
	StepValue StepKind = "value"
)

// kv is one ordered key/value pair attached to a Step. A slice, never a map:
// map iteration order is randomized per Go process (deliberately, since
// Go 1), so ANY map-typed field on Step would make Render's output
// non-deterministic run-to-run -- exactly the hazard the scenario-spec
// design names first ("Детерминизм записанных значений (map-order,
// float-формат, адреса)"). Keeping kv as an explicit slice sidesteps the
// hazard structurally: there is no map to accidentally range over.
type kv struct {
	key      string
	rendered string
}

// Step is one recorded moment in a Scenario's narrative -- a Given
// precondition, the When action, a Then assertion (with its outcome), or a
// bare Value capture. Exported so the artifact writer and the SPEC.md
// generator can walk s.Steps() without this package growing a second,
// parallel serialization path.
type Step struct {
	Kind StepKind
	Desc string
	// Values is Given/Value's ordered key/value payload -- always in the
	// order the caller passed them (see kv's doc comment for why this is a
	// slice, not a map). Empty for When/Then.
	Values []ValueFact
	// Passed is only meaningful for StepThen: whether the asserted condition
	// held. Zero value (false) for every other Kind.
	Passed       bool
	Subject      string
	Value        string
	Input        string
	HasInput     bool
	Expected     string
	HasExpected  bool
	Observations []Observation
	Context      *ArtifactContext
	In           map[string]string // Desc in other languages, see Scenario.In
	Mode         string            // see ArtifactStep.Mode
	Exact        string            // see ArtifactStep.Exact
}

// Observation holds the readable projection and optional exact typed payload
// for one real comparison made during a method execution.
type Observation struct {
	Name        string      `json:"name"`
	Input       string      `json:"input,omitempty"`
	Actual      string      `json:"actual"`
	Expected    string      `json:"expected"`
	Passed      bool        `json:"passed"`
	RawInput    *TypedValue `json:"raw_input,omitempty"`
	RawActual   *TypedValue `json:"raw_actual,omitempty"`
	RawExpected *TypedValue `json:"raw_expected,omitempty"`
}

// FixtureRef mirrors the portable shared conformance fixture reference.
type FixtureRef struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Path     string `json:"path"`
	Role     string `json:"role"`
	SHA256   string `json:"sha256"`
	RawBytes bool   `json:"raw_bytes"`
}

// ConditionEvidence records a condition actually observed by the producer.
type ConditionEvidence struct {
	Name    string `json:"name"`
	Matched bool   `json:"matched"`
}

// SelectionEvidence records producer-observed matched branches and selection.
type SelectionEvidence struct {
	Matched  []string `json:"matched"`
	Selected string   `json:"selected"`
}

// ByteSpan is a half-open byte range.
type ByteSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// DiagnosticValue contains only diagnostic fields supplied by its producer.
type DiagnosticValue struct {
	Code   string    `json:"code"`
	Class  *string   `json:"class,omitempty"`
	Reason *string   `json:"reason,omitempty"`
	Line   *int      `json:"line,omitempty"`
	Span   *ByteSpan `json:"span,omitempty"`
}

func decodeTypedObject(data []byte, label string, target any, required ...string) (map[string]json.RawMessage, error) {
	if trimmed := bytes.TrimSpace(data); len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("%s must be a JSON object", label)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("%s has trailing JSON data", label)
		}
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for _, name := range required {
		if _, ok := fields[name]; !ok {
			return nil, fmt.Errorf("%s.%s is required", label, name)
		}
	}
	for name, raw := range fields {
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return nil, fmt.Errorf("%s.%s must not be null", label, name)
		}
	}
	return fields, nil
}

func (span *ByteSpan) UnmarshalJSON(data []byte) error {
	type plain ByteSpan
	var decoded plain
	if _, err := decodeTypedObject(data, "byte_span", &decoded, "start", "end"); err != nil {
		return err
	}
	*span = ByteSpan(decoded)
	return nil
}

func (value *DiagnosticValue) UnmarshalJSON(data []byte) error {
	type plain DiagnosticValue
	var decoded plain
	if _, err := decodeTypedObject(data, "diagnostic", &decoded, "code"); err != nil {
		return err
	}
	*value = DiagnosticValue(decoded)
	return nil
}

// TypedValue mirrors the portable observed-value schema. Bytes contains
// base64 when Kind is "bytes".
type TypedValue struct {
	Kind          string                `json:"kind"`
	Bool          *bool                 `json:"bool,omitempty"`
	Text          *string               `json:"text,omitempty"`
	Encoding      string                `json:"encoding,omitempty"`
	Bytes         string                `json:"bytes,omitempty"`
	ScalarKind    string                `json:"scalar_kind,omitempty"`
	Integer       string                `json:"integer,omitempty"`
	FloatBits     string                `json:"float_bits,omitempty"`
	Fields        map[string]TypedValue `json:"fields,omitempty"`
	Items         []TypedValue          `json:"items,omitempty"`
	Diagnostic    *DiagnosticValue      `json:"diagnostic,omitempty"`
	decoded       bool
	hasBytes      bool
	hasFields     bool
	hasItems      bool
	hasScalarKind bool
}

// UnmarshalJSON accepts only the explicit typed envelope, never user-key wrappers.
func (value *TypedValue) UnmarshalJSON(data []byte) error {
	type plain TypedValue
	var decoded plain
	fields, err := decodeTypedObject(data, "typed_value", &decoded, "kind")
	if err != nil {
		return err
	}
	*value = TypedValue(decoded)
	value.decoded = true
	_, value.hasBytes = fields["bytes"]
	_, value.hasFields = fields["fields"]
	_, value.hasItems = fields["items"]
	_, value.hasScalarKind = fields["scalar_kind"]
	return nil
}

// MarshalJSON preserves explicit empty byte, object, and ordered array payloads. A
// value that holds itself has no JSON.
func (value TypedValue) MarshalJSON() ([]byte, error) {
	wire, ok := (&walk{}).wire(value)
	if !ok {
		return nil, errors.New("hotamspec: a TypedValue holds itself")
	}
	return json.Marshal(wire)
}

type plainTypedValue TypedValue

// wireValue is the JSON form of a TypedValue and of all it holds.
type wireValue struct {
	plainTypedValue
	Bytes      *string               `json:"bytes,omitempty"`
	ScalarKind *string               `json:"scalar_kind,omitempty"`
	Fields     *map[string]wireValue `json:"fields,omitempty"`
	Items      *[]wireValue          `json:"items,omitempty"`
}

func (w *walk) wire(value TypedValue) (wire wireValue, ok bool) {
	for _, held := range []reflect.Value{reflect.ValueOf(value.Fields), reflect.ValueOf(value.Items)} {
		leave, ok := w.enter(held)
		if !ok {
			return wireValue{}, false
		}
		defer leave()
	}
	wire.plainTypedValue = plainTypedValue(value)
	if value.Kind == "bytes" || value.Bytes != "" || value.hasBytes {
		wire.Bytes = &value.Bytes
	}
	if value.ScalarKind != "" || value.hasScalarKind {
		wire.ScalarKind = &value.ScalarKind
	}
	if value.Kind == "object" || value.Fields != nil || value.hasFields {
		var fields map[string]wireValue
		if value.Fields != nil {
			fields = make(map[string]wireValue, len(value.Fields))
		}
		for key, field := range value.Fields {
			if fields[key], ok = w.wire(field); !ok {
				return wireValue{}, false
			}
		}
		wire.Fields = &fields
	}
	if value.Kind == "array" || value.Items != nil || value.hasItems {
		var items []wireValue
		if value.Items != nil {
			items = make([]wireValue, len(value.Items))
		}
		for i := range value.Items {
			if items[i], ok = w.wire(value.Items[i]); !ok {
				return wireValue{}, false
			}
		}
		wire.Items = &items
	}
	return wire, true
}

// CaseContext carries shared case metadata. Test and Input are recorder-derived;
// Expected optionally supplies an independent oracle shared by property atoms.
type CaseContext struct {
	ID         string              `json:"id"`
	AtomIDs    []string            `json:"atom_ids,omitempty"`
	ClauseIDs  []string            `json:"clause_ids,omitempty"`
	Profile    string              `json:"profile,omitempty"`
	Target     string              `json:"target,omitempty"`
	Fixtures   []FixtureRef        `json:"fixtures,omitempty"`
	Conditions []ConditionEvidence `json:"conditions,omitempty"`
	Sides      []string            `json:"sides,omitempty"`
	Selection  *SelectionEvidence  `json:"selection,omitempty"`
	Expected   *TypedValue         `json:"-"`
	Operation  string              `json:"operation,omitempty"`
	Producer   string              `json:"producer,omitempty"`
}

func (ctx CaseContext) MarshalJSON() ([]byte, error) {
	type plain CaseContext
	wire := struct {
		plain
		ClauseIDs *[]string `json:"clause_ids,omitempty"`
	}{plain: plain(ctx)}
	if ctx.ClauseIDs != nil {
		wire.ClauseIDs = &ctx.ClauseIDs
	}
	return json.Marshal(wire)
}

// Bytes records exact bytes as base64 without decoding them as text.
func Bytes(value []byte) TypedValue {
	return TypedValue{Kind: "bytes", Encoding: "base64", Bytes: base64.StdEncoding.EncodeToString(value)}
}

// Text records an exact string, including an explicitly empty string.
func Text(value string) TypedValue {
	return TypedValue{Kind: "text", Text: stringPointer(value), ScalarKind: "string"}
}

// Integer records an exact decimal integer string.
func Integer(value string) TypedValue {
	return TypedValue{Kind: "integer", Integer: value, ScalarKind: "integer"}
}

// Float64Bits records the exact IEEE754 binary64 bits, including signed zero
// and NaN payload bits.
func Float64Bits(value float64) TypedValue {
	return TypedValue{Kind: "float", FloatBits: fmt.Sprintf("%016x", math.Float64bits(value)), ScalarKind: "float64"}
}

// Scalar records a primitive value with an explicit scalar kind. Known schema
// kinds are text/string, bool, integer, float/float64, and null; other scalar
// labels retain the same exact value under that label. Composite values panic
// instead of being silently flattened to text.
func Scalar(kind string, value any) TypedValue {
	if value == nil {
		if kind == "" || kind == "null" {
			return TypedValue{Kind: "null"}
		}
		panic(fmt.Sprintf("hotamspec: Scalar(%q): nil does not match the declared scalar kind", kind))
	}
	rv := reflect.ValueOf(value)
	typed := typedScalar(rv, kind)
	valid := false
	switch kind {
	case "text", "string":
		if typed.Kind == "text" {
			typed.ScalarKind = "string"
			valid = true
		}
	case "bool":
		if typed.Kind == "bool" {
			typed.ScalarKind = "bool"
			valid = true
		}
	case "integer":
		if text, ok := value.(string); ok {
			return Integer(text)
		}
		if typed.Kind == "integer" {
			typed.ScalarKind = "integer"
			valid = true
		}
	case "float", "float64":
		if typed.Kind == "float" {
			typed.ScalarKind = "float64"
			valid = true
		}
	case "null":
		break
	default:
		typed.ScalarKind = kind
		valid = true
	}
	if valid {
		return typed
	}
	panic(fmt.Sprintf("hotamspec: Scalar(%q): value of type %T has an incompatible scalar kind", kind, value))
}

func typedScalar(value reflect.Value, scalarKind string) TypedValue {
	switch value.Kind() {
	case reflect.String:
		text := value.String()
		return TypedValue{Kind: "text", Text: &text, ScalarKind: scalarKind}
	case reflect.Bool:
		boolean := value.Bool()
		return TypedValue{Kind: "bool", Bool: &boolean, ScalarKind: scalarKind}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return TypedValue{Kind: "integer", Integer: strconv.FormatInt(value.Int(), 10), ScalarKind: scalarKind}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return TypedValue{Kind: "integer", Integer: strconv.FormatUint(value.Uint(), 10), ScalarKind: scalarKind}
	case reflect.Float32, reflect.Float64:
		return TypedValue{Kind: "float", FloatBits: fmt.Sprintf("%016x", math.Float64bits(value.Float())), ScalarKind: scalarKind}
	default:
		panic(fmt.Sprintf("hotamspec: Scalar(%q): unsupported scalar type %T", scalarKind, value.Interface()))
	}
}

// Diagnostic records structured producer-supplied diagnostic data.
func Diagnostic(value DiagnosticValue) TypedValue {
	return TypedValue{Kind: "diagnostic", Diagnostic: copyDiagnostic(&value)}
}

// Object records a defensive copy of typed object fields.
func Object(fields map[string]TypedValue) TypedValue {
	copy := make(map[string]TypedValue, len(fields))
	for key, value := range fields {
		copy[key] = cloneTypedValue(value)
	}
	return TypedValue{Kind: "object", Fields: copy}
}

// Array records a defensive copy of ordered items, including an explicit empty array.
func Array(items []TypedValue) TypedValue {
	copy := make([]TypedValue, len(items))
	for i := range items {
		copy[i] = cloneTypedValue(items[i])
	}
	return TypedValue{Kind: "array", Items: copy}
}

func stringPointer(value string) *string { return &value }

func copyDiagnostic(value *DiagnosticValue) *DiagnosticValue {
	if value == nil {
		return nil
	}
	copy := *value
	if value.Class != nil {
		class := *value.Class
		copy.Class = &class
	}
	if value.Reason != nil {
		reason := *value.Reason
		copy.Reason = &reason
	}
	if value.Line != nil {
		line := *value.Line
		copy.Line = &line
	}
	if value.Span != nil {
		span := *value.Span
		copy.Span = &span
	}
	return &copy
}

// cloneTypedValue panics on a value that holds itself: JSON has no form for it.
func cloneTypedValue(value TypedValue) TypedValue { return (&walk{}).clone(value) }

func (w *walk) clone(value TypedValue) TypedValue {
	for _, held := range []reflect.Value{reflect.ValueOf(value.Fields), reflect.ValueOf(value.Items)} {
		leave, ok := w.enter(held)
		if !ok {
			panic("hotamspec: a TypedValue holds itself")
		}
		defer leave()
	}
	copy := value
	if value.Bool != nil {
		boolean := *value.Bool
		copy.Bool = &boolean
	}
	if value.Text != nil {
		text := *value.Text
		copy.Text = &text
	}
	if value.Fields != nil {
		copy.Fields = make(map[string]TypedValue, len(value.Fields))
		for key, field := range value.Fields {
			copy.Fields[key] = w.clone(field)
		}
	}
	if value.Items != nil {
		copy.Items = make([]TypedValue, len(value.Items))
		for i := range value.Items {
			copy.Items[i] = w.clone(value.Items[i])
		}
	}
	copy.Diagnostic = copyDiagnostic(value.Diagnostic)
	return copy
}
func cloneObservations(observations []Observation) []Observation {
	copy := append([]Observation(nil), observations...)
	for i := range copy {
		copy[i].RawInput = cloneTypedValuePointer(copy[i].RawInput)
		copy[i].RawActual = cloneTypedValuePointer(copy[i].RawActual)
		copy[i].RawExpected = cloneTypedValuePointer(copy[i].RawExpected)
	}
	return copy
}

func cloneTypedValuePointer(value *TypedValue) *TypedValue {
	if value == nil {
		return nil
	}
	copy := cloneTypedValue(*value)
	return &copy
}

func cloneCaseContext(value *CaseContext) *CaseContext {
	if value == nil {
		return nil
	}
	copy := *value
	copy.AtomIDs = append([]string(nil), value.AtomIDs...)
	if value.ClauseIDs != nil {
		copy.ClauseIDs = append([]string{}, value.ClauseIDs...)
	}
	copy.Fixtures = append([]FixtureRef(nil), value.Fixtures...)
	copy.Conditions = append([]ConditionEvidence(nil), value.Conditions...)
	copy.Sides = append([]string(nil), value.Sides...)
	if value.Selection != nil {
		selection := *value.Selection
		if value.Selection.Matched != nil {
			selection.Matched = append([]string{}, value.Selection.Matched...)
		}
		copy.Selection = &selection
	}
	copy.Expected = cloneTypedValuePointer(value.Expected)
	return &copy
}
func observationsHaveRawValues(observations []Observation) bool {
	for _, observation := range observations {
		if observation.RawInput != nil || observation.RawActual != nil || observation.RawExpected != nil {
			return true
		}
	}
	return false
}

// Component is the local structural mirror of ontology.Component; Measured is
// explicit even when false, and is never inferred from a declared version.
type Component struct {
	ID       string `json:"id"`
	Role     string `json:"role"`
	Version  string `json:"version,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Measured bool   `json:"measured"`
}

// ArtifactContext carries explicitly supplied implementation and runtime
// producer/target/component provenance for an observation.
type ArtifactContext struct {
	Implementation        string      `json:"implementation,omitempty"`
	ImplementationVersion string      `json:"implementation_version,omitempty"`
	SpecVersion           string      `json:"spec_version,omitempty"`
	Profile               string      `json:"profile,omitempty"`
	Target                string      `json:"target,omitempty"`
	Operation             string      `json:"operation,omitempty"`
	Producer              string      `json:"producer,omitempty"`
	Components            []Component `json:"components,omitempty"`
}

func copyArtifactContext(ctx *ArtifactContext) *ArtifactContext {
	if ctx == nil {
		return nil
	}
	copy := *ctx
	copy.Components = append([]Component(nil), ctx.Components...)
	sort.Slice(copy.Components, func(i, j int) bool {
		left, right := copy.Components[i], copy.Components[j]
		if left.ID != right.ID {
			return left.ID < right.ID
		}
		if left.Role != right.Role {
			return left.Role < right.Role
		}
		if left.Version != right.Version {
			return left.Version < right.Version
		}
		if left.SHA256 != right.SHA256 {
			return left.SHA256 < right.SHA256
		}
		return !left.Measured && right.Measured
	})
	return &copy
}

type observedCarrier interface {
	hotamObservation() (any, []Observation)
}

// ObservedValue wraps a method's return value together with comparisons made
// during that same execution. TypedValue is the separate raw schema payload.
type ObservedValue[V any] struct {
	Value        V
	Observations []Observation
}

func (o ObservedValue[V]) hotamObservation() (any, []Observation) {
	return o.Value, cloneObservations(o.Observations)
}

// Observed binds method output to comparisons without executing the method.
func Observed[V any](value V, nested ...Observation) ObservedValue[V] {
	return ObservedValue[V]{Value: value, Observations: cloneObservations(nested)}
}

// Observe describes an actual comparison using Scenario.Eq's equality and
// lossless-constant coercion rules; the kind of input never changes the verdict.
// Fact reports a failed comparison to its real testing.T when it receives it
// through Observed.
func Observe(name string, input, actual, expected any) Observation {
	passed := equalValues(actual, expected)
	if !hasTypedValue(input) && !hasTypedValue(actual) && !hasTypedValue(expected) {
		return Observation{
			Name: name, Input: renderValue(input), Actual: renderValue(actual),
			Expected: renderExpected(actual, expected), Passed: passed,
		}
	}
	rawInput := typedValue(input)
	rawActual := typedValue(actual)
	rawExpected := typedValue(expected)
	return Observation{
		Name: name, Input: renderTypedValue(rawInput), Actual: renderTypedValue(rawActual),
		Expected: renderTypedValue(rawExpected),
		Passed:   passed,
		RawInput: &rawInput, RawActual: &rawActual, RawExpected: &rawExpected,
	}
}

// ValueFact is one exported (key, canonically-rendered value) pair from a Given
// or Value step.
type ValueFact struct {
	Key   string
	Value string
}

// Scenario narrates one verified_by test's proof, in Given/When/Then/Value
// steps, while asserting through the underlying T exactly as a hand-written
// test would. Construct with Scenario(t, reqID, title); call Given/When/
// Then/Value as the test proceeds.
type Scenario struct {
	t     T
	reqID string
	title string
	steps []Step

	titleIn map[string]string // title in other languages, see In
	worded  bool              // In was used

	defaultWhen  string // WithWhen; "" = none
	whenDone     bool   // explicit When seen, or default already resolved
	mode         string
	caseContext  *CaseContext
	caseInput    *TypedValue
	caseExpected *TypedValue
}

// Option configures NewScenario.
type Option func(*Scenario)

// WithWhen sets a default When narration: if the test never calls s.When
// before its first Then/Eq/Value, the recorder inserts StepWhen(desc) right
// there -- the recorded steps are exactly those of an explicit s.When(desc)
// at that point. An explicit s.When always takes precedence (no duplicate).
// Removes the `s.When("init")` boilerplate repeated across a file's scenarios.
func WithWhen(desc string) Option {
	return func(s *Scenario) { s.defaultWhen = desc }
}

// RecordDirEnv is the environment variable that switches Scenario into
// record-mode: WRITTEN ONLY BY THE ENGINE (internal/gate/test_exec.go's
// record-mode runner, the scenario-spec design), never
// by the author of a verified_by test and never by the test's own code. When
// set to a non-empty directory path, every Scenario constructed via
// NewScenario in that `go test` process registers a t.Cleanup that
// serializes its recorded steps to a canonical JSON artifact under that
// directory once the test finishes -- see NewScenario's doc comment for the
// exact file-naming and content contract. When unset (the default -- what
// every plain `go test` invocation sees, including a human running `go test
// ./...` locally), NewScenario writes nothing at all: a Scenario-based test
// is byte-for-byte the same plain-assertions run,
// record-mode is purely additive.
const RecordDirEnv = "HOTAM_RECORD_DIR"

// Artifact is the canonical JSON shape written to
// <HOTAM_RECORD_DIR>/<reqID>__<TestName>.json in record-mode -- one artifact
// per Scenario instance. Struct fields retain declaration order; the only
// object maps in typed values have string keys, which encoding/json sorts.
// Thus identical scenario inputs produce byte-identical JSON.
type Artifact struct {
	ReqID        string            `json:"req_id"`
	Test         string            `json:"test"`
	Title        string            `json:"title"`
	TitleIn      map[string]string `json:"title_in,omitempty"`
	Steps        []ArtifactStep    `json:"steps"`
	Verdict      string            `json:"verdict"`
	Mode         string            `json:"mode,omitempty"`
	Case         *CaseContext      `json:"case,omitempty"`
	CaseInput    *TypedValue       `json:"case_input,omitempty"`
	CaseExpected *TypedValue       `json:"case_expected,omitempty"`
}

// ArtifactStep is one Step's JSON projection. New detail fields are omitted
// when unused so existing Given/When/Value artifacts retain their shape.
type ArtifactStep struct {
	Kind         StepKind          `json:"kind"`
	Desc         string            `json:"desc"`
	Values       []ArtifactFact    `json:"values,omitempty"`
	Passed       bool              `json:"passed,omitempty"`
	Subject      string            `json:"subject,omitempty"`
	Value        string            `json:"value,omitempty"`
	Input        *string           `json:"input,omitempty"`
	Expected     *string           `json:"expected,omitempty"`
	Observations []Observation     `json:"observations,omitempty"`
	Context      *ArtifactContext  `json:"context,omitempty"`
	In           map[string]string `json:"in,omitempty"`
	// Mode is "rule" for a supporting example of a rule: its method carries a body.
	Mode string `json:"mode,omitempty"`
	// Exact tells apart the values of a fact that read alike, such as [] and [""]:
	// the digest of the typed value, only where the text may hide something.
	Exact string `json:"exact,omitempty"`
}

// ArtifactFact is one Fact's JSON projection -- Key/Value, in the exact
// order Step.Values already holds them (call order, per kv's own doc
// comment: never re-sorted, since Given/Value are ordered slices, not maps).
type ArtifactFact struct {
	Key   string `json:"k"`
	Value string `json:"v"`
}

// NewScenario starts a story about requirement reqID under a human-readable
// title. Under the atoms profile reqID is the id of an atom or of an existing
// requirement; the engine refuses one that matches neither.
//
// When RecordDirEnv is set, the scenario is written there as canonical JSON
// after the test function returns. That never changes whether the test passes;
// a record that cannot be written fails the test instead of being lost.
//
// Options: WithWhen(desc) sets a default When step for scenarios that all
// repeat the same action.
func NewScenario(t T, reqID, title string, opts ...Option) *Scenario {
	t.Helper()
	s := &Scenario{t: t, reqID: reqID, title: title}
	for _, o := range opts {
		o(s)
	}
	s.record()
	return s
}

// record has the scenario written once its test ends. Its file name is taken now:
// scenarios are written in the reverse of the order they were started in.
func (s *Scenario) record() {
	dir := os.Getenv(RecordDirEnv)
	rt, ok := s.t.(recordT)
	if !ok || dir == "" && os.Getenv("HOTAM_RECORD_STDOUT") != "1" {
		return
	}
	name := artifactFileName(s.reqID, rt.Name())
	if dir != "" {
		name = artifactNames.next(dir, name, s.mode != "")
	}
	rt.Cleanup(func() { s.writeArtifact(rt, dir, name) })
}

// artifactNames gives every scenario a file of its own: two of one test, those of
// TestA/b_c and TestA/b/c, of TestA/x and TestA/X, of TestA and TestA/_000002.
var artifactNames = nameCounter{used: map[string]int{}, taken: map[string]bool{}}

type nameCounter struct {
	sync.Mutex
	used  map[string]int  // by name without a number
	taken map[string]bool // by file name
}

func (c *nameCounter) next(dir, name string, atom bool) string {
	c.Lock()
	defer c.Unlock()
	base := strings.TrimSuffix(name, ".json")
	if atom {
		base += "__atom"
	}
	key := strings.ToLower(filepath.Join(dir, base))
	for {
		c.used[key]++
		file := base
		switch n := c.used[key]; {
		case atom:
			file += fmt.Sprintf("-%06d", n)
		case n > 1:
			file += fmt.Sprintf("__%06d", n)
		}
		file += ".json"
		if at := strings.ToLower(filepath.Join(dir, file)); !c.taken[at] {
			c.taken[at] = true
			return file
		}
	}
}

// requireWholeTranslation fails a story worded in a language only in part: its
// page would mix two languages. A story that already failed or was skipped may
// have stopped halfway and is left alone.
func (s *Scenario) requireWholeTranslation(rt recordT) {
	rt.Helper()
	if skipper, ok := rt.(interface{ Skipped() bool }); rt.Failed() || ok && skipper.Skipped() {
		return
	}
	languages := maps.Clone(s.titleIn)
	if languages == nil {
		languages = map[string]string{}
	}
	for _, step := range s.steps {
		maps.Copy(languages, step.In)
	}
	for _, language := range slices.Sorted(maps.Keys(languages)) {
		var missing []string
		if s.titleIn[language] == "" {
			missing = append(missing, fmt.Sprintf("the title %q", s.title))
		}
		for _, step := range s.steps {
			if step.Kind != StepValue && step.Desc != "" && step.In[language] == "" {
				missing = append(missing, fmt.Sprintf("%s %q", step.Kind, step.Desc))
			}
		}
		if len(missing) > 0 {
			rt.Errorf("hotamspec: the scenario of %s is worded in %q only in part; add In(%q, ...) after %s", s.reqID, language, language, strings.Join(missing, ", "))
		}
	}
}

// writeArtifact renders s as canonical JSON and writes it to
// <dir>/<reqID>__<sanitized test name>.json, called from the t.Cleanup
// NewScenario registers in record-mode. verdict is "pass" unless rt reports
// the test already Failed() by the time Cleanup runs (t.Failed() reflects
// every t.Error/t.Errorf/t.Fatal call made during the test, including ones
// this Scenario's own Then steps made, and any the test's surrounding code
// made directly) -- so verdict is a DERIVED summary of the same signal
// go test's own PASS/FAIL line already carries, never a second, independently
// -trackable notion of success a forged artifact could disagree with go
// test's real exit code about.
//
// A skipped test proves nothing, whatever it checked before: nothing is written.
func (s *Scenario) writeArtifact(rt recordT, dir, name string) {
	rt.Helper()
	if skipper, ok := rt.(interface{ Skipped() bool }); ok && skipper.Skipped() && !rt.Failed() {
		return
	}
	verdict := "pass"
	if rt.Failed() {
		verdict = "fail"
	}
	steps := make([]ArtifactStep, 0, len(s.steps))
	for _, st := range s.steps {
		values := make([]ArtifactFact, 0, len(st.Values))
		for _, f := range st.Values {
			values = append(values, ArtifactFact{Key: f.Key, Value: f.Value})
		}
		artifactStep := ArtifactStep{
			Kind: st.Kind, Desc: st.Desc, Values: values, Passed: st.Passed,
			Subject: st.Subject, Value: st.Value, In: st.In, Mode: st.Mode, Exact: st.Exact,
		}
		if st.HasInput {
			input := st.Input
			artifactStep.Input = &input
		}
		if st.HasExpected {
			expected := st.Expected
			artifactStep.Expected = &expected
		}
		artifactStep.Observations = cloneObservations(st.Observations)
		artifactStep.Context = copyArtifactContext(st.Context)
		steps = append(steps, artifactStep)
	}
	art := Artifact{
		ReqID:        s.reqID,
		Test:         rt.Name(),
		Title:        s.title,
		TitleIn:      s.titleIn,
		Steps:        steps,
		Verdict:      verdict,
		Mode:         s.mode,
		Case:         cloneCaseContext(s.caseContext),
		CaseInput:    cloneTypedValuePointer(s.caseInput),
		CaseExpected: cloneTypedValuePointer(s.caseExpected),
	}
	// JSON would put the same mark in the place of any such byte.
	if text, bad := notText(reflect.ValueOf(art)); bad {
		rt.Errorf("hotamspec: %q of %s is not valid UTF-8, and a record would not keep it; record such data with hotamspec.Bytes", text, s.reqID)
		return
	}
	if os.Getenv("HOTAM_RECORD_STDOUT") == "1" {
		line, err := json.Marshal(art)
		if err != nil {
			rt.Errorf("hotamspec: marshal artifact: %v", err)
			return
		}
		fmt.Printf("HOTAMSPEC_ARTIFACT:%s\n", line)
	}
	if dir == "" {
		return
	}
	data, err := json.MarshalIndent(art, "", "  ")
	if err != nil {
		rt.Errorf("hotamspec: record-mode: could not marshal artifact for %s/%s: %v", s.reqID, rt.Name(), err)
		return
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		rt.Errorf("hotamspec: record-mode: could not write artifact %s: %v", name, err)
	}
}

// notText finds a string in a record that is not valid UTF-8.
func notText(rv reflect.Value) (string, bool) {
	switch rv.Kind() {
	case reflect.String:
		return rv.String(), !utf8.ValidString(rv.String())
	case reflect.Ptr:
		if !rv.IsNil() {
			return notText(rv.Elem())
		}
	case reflect.Slice:
		for i := 0; i < rv.Len(); i++ {
			if text, bad := notText(rv.Index(i)); bad {
				return text, true
			}
		}
	case reflect.Map:
		for i := rv.MapRange(); i.Next(); {
			for _, part := range []reflect.Value{i.Key(), i.Value()} {
				if text, bad := notText(part); bad {
					return text, true
				}
			}
		}
	case reflect.Struct:
		for i := 0; i < rv.NumField(); i++ {
			if text, bad := notText(rv.Field(i)); bad {
				return text, true
			}
		}
	}
	return "", false
}

// artifactNameLimit keeps the name of a record, with the numbers added to it, within
// what file systems take.
const artifactNameLimit = 150

// artifactFileName is <reqID>__<test name>.json with only letters, digits, dots,
// dashes and underscores: a subtest may be called "12:30" or "a|b", which Windows
// takes for no file name. The whole name of the test stands in the record.
func artifactFileName(reqID, testName string) string {
	safe := []byte(reqID + "__" + testName)
	for i, c := range safe {
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_') {
			safe[i] = '_'
		}
	}
	return string(safe[:min(len(safe), artifactNameLimit)]) + ".json"
}

// ReqID returns the requirement anchor this Scenario narrates.
func (s *Scenario) ReqID() string { return s.reqID }

// Title returns the scenario's human-readable title.
func (s *Scenario) Title() string { return s.title }

// Steps returns the recorded steps in call order -- a defensive copy, so a
// caller (e.g. a future artifact writer) cannot mutate the Scenario's own
// internal slice.
func (s *Scenario) Steps() []Step {
	out := make([]Step, len(s.steps))
	copy(out, s.steps)
	for i := range out {
		out[i].Values = append([]ValueFact(nil), s.steps[i].Values...)
		out[i].Observations = cloneObservations(s.steps[i].Observations)
		out[i].Context = copyArtifactContext(s.steps[i].Context)
		out[i].In = maps.Clone(s.steps[i].In)
	}
	return out
}

// In words the last step in another language of the domain; before the first
// step it words the title. A story without In is shown as written; one that uses
// it for a language must word its title and every step in that language, or its
// test fails. The default step of WithWhen has no place for In: call When.
//
//	s.When("the customer pays")
//	s.In("ru", "покупатель платит")
//
// After Eq give the label only: the value is taken from execution, as in Eq.
func (s *Scenario) In(language, text string) {
	s.t.Helper()
	if strings.TrimSpace(language) == "" || strings.TrimSpace(text) == "" {
		s.t.Fatalf("hotamspec: In(%q, %q) needs a language and a text", language, text)
		return
	}
	texts := &s.titleIn
	if last := len(s.steps) - 1; last >= 0 {
		texts = &s.steps[last].In
		if s.steps[last].Kind == StepValue {
			s.t.Fatalf("hotamspec: In(%q, %q) follows Value, which has no words to translate", language, text)
			return
		}
		if s.steps[last].HasExpected {
			text += " " + s.steps[last].Value
		}
	}
	if _, twice := (*texts)[language]; twice {
		s.t.Fatalf("hotamspec: In(%q, %q) repeats a language already given for the same step", language, text)
		return
	}
	if *texts == nil {
		*texts = map[string]string{}
	}
	(*texts)[language] = text
	if rt, ok := s.t.(recordT); ok && !s.worded {
		s.worded = true
		rt.Cleanup(func() { s.requireWholeTranslation(rt) }) // runs before the artifact is written
	}
}

// Given records a precondition the scenario starts from. kvPairs is an optional
// list of alternating keys and values:
//
//	s.Given("a package with one outstanding blocker", "rule_id", "ac-orphan")
//
// An odd-length list fails the test at once instead of dropping the last key.
func (s *Scenario) Given(desc string, kvPairs ...any) {
	s.t.Helper()
	facts, ok := pairsToFacts(kvPairs)
	if !ok {
		s.t.Fatalf("hotamspec: Given(%q, ...) called with an odd number of key/value arguments (%d) -- pass alternating key, value pairs", desc, len(kvPairs))
		return
	}
	s.steps = append(s.steps, Step{Kind: StepGiven, Desc: desc, Values: facts})
}

// When names the action under test. It is narrative only: call the real method
// directly and judge its result in the Then steps that follow.
func (s *Scenario) When(desc string) {
	s.whenDone = true
	s.steps = append(s.steps, Step{Kind: StepWhen, Desc: desc})
}

// ensureWhen records the default When (WithWhen) exactly once, immediately
// before the first Then/Eq/Value step, unless the test already called When
// explicitly (an explicit When always wins; a later explicit When appends
// normally). The result is identical to an explicit s.When(desc) call placed
// there.
func (s *Scenario) ensureWhen() {
	if s.whenDone {
		return
	}
	s.whenDone = true
	if s.defaultWhen != "" {
		s.steps = append(s.steps, Step{Kind: StepWhen, Desc: s.defaultWhen})
	}
}

// Then asserts cond and records the outcome. A false cond is reported with
// t.Errorf, not Fatalf, so later steps still report; Then returns cond for a
// caller that wants to stop.
func (s *Scenario) Then(desc string, cond bool) bool {
	s.t.Helper()
	s.ensureWhen()
	if !cond {
		s.t.Errorf("hotamspec: Then(%q) failed for %s (%s)", desc, s.reqID, s.title)
	}
	s.steps = append(s.steps, Step{Kind: StepThen, Desc: desc, Passed: cond})
	return cond
}

// Eq asserts got == want and records the outcome with the VALUE taken from
// execution, not from the author's hand: the recorded StepThen's Desc is
// `label + " " + renderValue(got)`, so the narrated number/string is whatever
// the code actually produced -- an author cannot write "born 1990" in the text
// while the code asserts 1987.
//
// EQUALITY RULE (strict on type and on value): after dereferencing non-nil
// pointers on both sides, got and want must have the SAME dynamic type AND hold
// the same data (sameData), never merely print alike: []string{""} differs from
// []string{}. Floats compare by their bits; a struct with unexported fields
// that writes its own text (time.Time) compares by that text. Functions are equal
// only when both are nil. So
// Eq("x", 1, 1.0) FAILS (int vs float64). ERRORS: a want
// that is a non-nil error also matches any got error that wraps it
// (errors.Is), so a sentinel matches itself returned with added context;
// otherwise errors compare by type and Error() text like any value. A nil
// slice and an empty slice of the same type are equal: both mean "no items".
// CONVENIENCE FOR CONSTANTS: Go erases "untyped constant" at runtime, so a
// want whose type is a predeclared default constant type (bool, int, rune/
// int32, float64, string) is converted to got's type when got's basic kind is
// in the same family (bool; any int/uint kind; float32/float64; string) and
// the conversion is lossless (round-trips; no overflow/truncation). Hence
// Eq("year", BirthYear(1987), 1987) and Eq("kind", Kind("a"), "a") pass, while
// int vs float never converts across families. On mismatch it reports via
// t.Errorf (non-fatal, like Then) including label, both renderings and types.
// A comparison involving a TypedValue instead uses exact structural identity,
// so byte payloads, scalar kinds, diagnostic-field presence, and float bits
// remain distinct without changing ordinary Fact behavior.
// Prefer Eq for value facts ("blocker_count is 0"), Then for boolean
// predicates ("sign-off is rejected").
func (s *Scenario) Eq(label string, got, want any) bool {
	s.t.Helper()
	equal, _, _ := s.eq(label, got, want)
	return equal
}

func (s *Scenario) eq(label string, got, want any) (bool, string, string) {
	s.t.Helper()
	s.ensureWhen()
	g, w := derefValue(got), derefValue(want)
	w = coerceConst(g, w)
	var gotS, wantS string
	var equal bool
	typedComparison := hasTypedValue(got) || hasTypedValue(want)
	var rawGot, rawWant TypedValue
	if typedComparison {
		rawGot, rawWant = typedValue(got), typedValue(want)
		gotS, wantS = renderTypedValue(rawGot), renderTypedValue(rawWant)
		equal = equalTypedValues(&rawGot, &rawWant)
	} else {
		gotS, wantS = renderValue(got), renderValue(w)
		equal = plainEqual(got, want, g, w)
	}
	if !equal {
		s.t.Errorf("hotamspec: Eq(%q) failed for %s (%s): got %s (%T), want %s (%T)", label, s.reqID, s.title, gotS, g, wantS, w)
	}
	observation := Observation{Name: label, Actual: gotS, Expected: wantS, Passed: equal}
	if typedComparison {
		observation.RawActual, observation.RawExpected = &rawGot, &rawWant
	}
	s.steps = append(s.steps, Step{
		Kind: StepThen, Desc: label + " " + gotS, Passed: equal,
		Subject: label, Value: gotS, Expected: wantS, HasExpected: true,
		Observations: []Observation{observation},
	})
	return equal, gotS, wantS
}

// eqWithin is eq for WithTolerance: got must be a float, want any number,
// and they agree when |got-want| <= tolerance. ok is false (after Fatalf)
// when the types do not fit.
func (s *Scenario) eqWithin(label string, got, want any, tolerance float64) (equal bool, gotS, wantS string, ok bool) {
	s.t.Helper()
	s.ensureWhen()
	g, w := derefValue(got), derefValue(want)
	gotFloat, gotOK := numberOf(g, true)
	wantFloat, wantOK := numberOf(w, false)
	if !gotOK || !wantOK {
		s.t.Fatalf("hotamspec: WithTolerance needs a float result and a numeric want for %s: got %T, want %T", label, g, w)
		return false, "", "", false
	}
	if !exactFloat(w) {
		s.t.Fatalf("hotamspec: WithTolerance cannot compare %s: a float holds no exact %v", label, w)
		return false, "", "", false
	}
	gotS = renderValue(got)
	wantS = renderValue(w) + " ± " + strconv.FormatFloat(tolerance, 'g', -1, 64)
	equal = math.Abs(gotFloat-wantFloat) <= tolerance
	if !equal {
		s.t.Errorf("hotamspec: Eq(%q) failed for %s (%s): got %s, want %s", label, s.reqID, s.title, gotS, wantS)
	}
	observation := Observation{Name: label, Actual: gotS, Expected: wantS, Passed: equal}
	s.steps = append(s.steps, Step{
		Kind: StepThen, Desc: label + " " + gotS, Passed: equal,
		Subject: label, Value: gotS, Expected: wantS, HasExpected: true,
		Observations: []Observation{observation},
	})
	return equal, gotS, wantS, true
}

// exactFloat reports whether an integer keeps its value as a float64.
func exactFloat(value any) bool {
	rv, accuracy := reflect.ValueOf(value), big.Exact
	switch {
	case rv.CanInt():
		_, accuracy = new(big.Float).SetInt64(rv.Int()).Float64()
	case rv.CanUint():
		_, accuracy = new(big.Float).SetUint64(rv.Uint()).Float64()
	}
	return accuracy == big.Exact
}

// numberOf reads a float (and, unless floatOnly, an integer) as float64.
func numberOf(value any, floatOnly bool) (float64, bool) {
	if value == nil {
		return 0, false
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.Float(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), !floatOnly
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(rv.Uint()), !floatOnly
	}
	return 0, false
}

func renderExpected(got, want any) string {
	return renderValue(coerceConst(derefValue(got), derefValue(want)))
}

// derefValue follows pointers; one that leads back to itself stays a pointer.
func derefValue(value any) any {
	var path walk
	for value != nil {
		reflected := reflect.ValueOf(value)
		if reflected.Kind() != reflect.Ptr || reflected.IsNil() {
			break
		}
		if _, ok := path.enter(reflected); !ok {
			break
		}
		value = reflected.Elem().Interface()
	}
	return value
}

func equalValues(got, want any) bool {
	if hasTypedValue(got) || hasTypedValue(want) {
		actual, expected := typedValue(got), typedValue(want)
		return equalTypedValues(&actual, &expected)
	}
	g, w := derefValue(got), derefValue(want)
	w = coerceConst(g, w)
	return plainEqual(got, want, g, w)
}

// plainEqual is the equality of fact mode; g and w are got and want after
// pointer dereferencing and constant coercion.
func plainEqual(got, want, g, w any) bool {
	actual, gotError := got.(error)
	expected, wantError := want.(error)
	if gotError && wantError && !nilPointer(got) && !nilPointer(want) {
		return reflect.TypeOf(g) == reflect.TypeOf(w) && actual.Error() == expected.Error() || errorMatches(got, want)
	}
	return sameData(g, w)
}

func nilPointer(value any) bool {
	rv := reflect.ValueOf(value)
	return rv.Kind() == reflect.Ptr && rv.IsNil()
}

// sameData reports whether got and want have one dynamic type and hold the same
// data. A nil slice or map equals an empty one.
func sameData(got, want any) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return sameValue(reflect.ValueOf(got), reflect.ValueOf(want), map[visit]bool{})
}

// sameEntries pairs every entry of a with one of b that no other entry took. Keys
// compare by data too, so pointer keys need not be one address.
func sameEntries(a, b reflect.Value, seen map[visit]bool) bool {
	if kind := a.Type().Key().Kind(); kind == reflect.String || constFamily(kind) == "int" {
		for i := a.MapRange(); i.Next(); {
			if other := b.MapIndex(i.Key()); !other.IsValid() || !sameValue(i.Value(), other, seen) {
				return false
			}
		}
		return true
	}
	// Read as pairs: a NaN key is found by no lookup.
	var others [][2]reflect.Value
	for i := b.MapRange(); i.Next(); {
		others = append(others, [2]reflect.Value{i.Key(), i.Value()})
	}
	taken := make([]bool, len(others))
	for i := a.MapRange(); i.Next(); {
		found := false
		for n := 0; !found && n < len(others); n++ {
			if taken[n] {
				continue
			}
			trial := maps.Clone(seen) // a failed comparison leaves no trace
			found = sameValue(i.Key(), others[n][0], trial) && sameValue(i.Value(), others[n][1], trial)
			taken[n] = found
		}
		if !found {
			return false
		}
	}
	return true
}

type visit struct {
	a, b uintptr
	t    reflect.Type
	n    int // items of a slice: x[:1] is not x
}

// met reports whether a and b are one object or are already being compared.
func met(a, b reflect.Value, seen map[visit]bool) bool {
	key := visit{a: a.Pointer(), b: b.Pointer(), t: a.Type()}
	if a.Kind() == reflect.Slice {
		key.n = a.Len()
	}
	if key.a == key.b || seen[key] {
		return true
	}
	seen[key] = true
	return false
}

func sameValue(a, b reflect.Value, seen map[visit]bool) bool {
	if a.Type() != b.Type() {
		return false
	}
	if a.CanInterface() && comparesByText(a) {
		return renderValue(a.Interface()) == renderValue(b.Interface())
	}
	switch a.Kind() {
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() == b.Uint()
	case reflect.Float32, reflect.Float64:
		return math.Float64bits(a.Float()) == math.Float64bits(b.Float())
	case reflect.Complex64, reflect.Complex128:
		x, y := a.Complex(), b.Complex()
		return math.Float64bits(real(x)) == math.Float64bits(real(y)) && math.Float64bits(imag(x)) == math.Float64bits(imag(y))
	case reflect.String:
		return a.String() == b.String()
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return false
		}
		if a.Kind() == reflect.Slice && a.Len() > 0 && met(a, b, seen) {
			return true
		}
		for i := 0; i < a.Len(); i++ {
			if !sameValue(a.Index(i), b.Index(i), seen) {
				return false
			}
		}
		return true
	case reflect.Map:
		if a.Len() != b.Len() {
			return false
		}
		return a.Len() == 0 || met(a, b, seen) || sameEntries(a, b, seen)
	case reflect.Ptr:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() && b.IsNil()
		}
		return met(a, b, seen) || sameValue(a.Elem(), b.Elem(), seen)
	case reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() && b.IsNil()
		}
		return sameValue(a.Elem(), b.Elem(), seen)
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if !sameValue(a.Field(i), b.Field(i), seen) {
				return false
			}
		}
		return true
	case reflect.Func:
		// The address is that of the code: two bound methods share it with different
		// receivers, so nothing says that they do the same.
		return a.IsNil() && b.IsNil()
	default: // chan, unsafe pointer
		return a.Pointer() == b.Pointer()
	}
}

// comparesByText: an error is its message, and a struct that hides fields and
// writes its own text is that text.
func comparesByText(v reflect.Value) bool {
	switch {
	case v.Kind() == reflect.Interface, v.Kind() == reflect.Ptr && v.IsNil():
		return false // an interface compares by its dynamic value
	}
	t := v.Type()
	if t.Implements(errorType) {
		return true
	}
	if t.Kind() != reflect.Struct || (!t.Implements(stringerType) && !t.Implements(formatterType)) {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if !t.Field(i).IsExported() {
			return true
		}
	}
	return false
}

// equalTypedValues compares exact payloads, not private decoder bookkeeping.
func equalTypedValues(a, b *TypedValue) bool {
	if !validTypedCollection(a) || !validTypedCollection(b) {
		return false
	}
	bytesA := a.Bytes != "" || a.hasBytes || (!a.decoded && a.Kind == "bytes")
	bytesB := b.Bytes != "" || b.hasBytes || (!b.decoded && b.Kind == "bytes")
	if a.Kind != b.Kind || a.Encoding != b.Encoding || a.Bytes != b.Bytes ||
		bytesA != bytesB || a.ScalarKind != b.ScalarKind ||
		a.Integer != b.Integer || a.FloatBits != b.FloatBits ||
		!reflect.DeepEqual(a.Text, b.Text) || !reflect.DeepEqual(a.Bool, b.Bool) ||
		!reflect.DeepEqual(a.Diagnostic, b.Diagnostic) ||
		(a.Fields == nil) != (b.Fields == nil) || len(a.Fields) != len(b.Fields) ||
		(a.Items == nil) != (b.Items == nil) || len(a.Items) != len(b.Items) {
		return false
	}
	for key, field := range a.Fields {
		other, ok := b.Fields[key]
		if !ok || !equalTypedValues(&field, &other) {
			return false
		}
	}
	for i := range a.Items {
		if !equalTypedValues(&a.Items[i], &b.Items[i]) {
			return false
		}
	}
	return true
}

func validTypedCollection(value *TypedValue) bool {
	if value.Kind != "object" && value.Kind != "array" {
		return true
	}
	if value.Text != nil || value.Bool != nil || value.Encoding != "" ||
		value.Bytes != "" || value.hasBytes || value.ScalarKind != "" || value.hasScalarKind ||
		value.Integer != "" || value.FloatBits != "" || value.Diagnostic != nil {
		return false
	}
	if value.Kind == "object" {
		return value.Fields != nil && value.Items == nil && !value.hasItems
	}
	return value.Items != nil && value.Fields == nil && !value.hasFields
}

func hasTypedValue(value any) bool {
	switch value.(type) {
	case TypedValue, *TypedValue:
		return true
	default:
		return false
	}
}

func typedValuePointer(value any) *TypedValue {
	typed := typedValue(value)
	return &typed
}

func typedValue(value any) TypedValue { return (&walk{}).typed(value) }

func (w *walk) typed(value any) TypedValue {
	if typed, ok := value.(TypedValue); ok {
		return cloneTypedValue(typed)
	}
	if typed, ok := value.(*TypedValue); ok {
		if typed == nil {
			return TypedValue{Kind: "null"}
		}
		return cloneTypedValue(*typed)
	}
	if value == nil {
		return TypedValue{Kind: "null"}
	}
	rv := reflect.ValueOf(value)
	if err, ok := value.(error); ok && !(rv.Kind() == reflect.Ptr && rv.IsNil()) {
		// An error is its message, as renderValue shows it; following the
		// pointer first would expose the error's private fields instead.
		text := err.Error()
		return TypedValue{Kind: "text", Text: &text, ScalarKind: "error"}
	}
	leave, ok := w.enter(rv)
	if !ok {
		text := cycleText
		return TypedValue{Kind: "text", Text: &text, ScalarKind: "cycle"}
	}
	defer leave()
	switch rv.Kind() {
	case reflect.Interface, reflect.Ptr:
		if rv.IsNil() {
			return TypedValue{Kind: "null"}
		}
		return w.typed(rv.Elem().Interface())
	case reflect.String:
		return Text(rv.String())
	case reflect.Bool:
		boolean := rv.Bool()
		return TypedValue{Kind: "bool", Bool: &boolean, ScalarKind: "bool"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return Integer(strconv.FormatInt(rv.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return Integer(strconv.FormatUint(rv.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		return Float64Bits(rv.Float())
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return Bytes(rv.Bytes())
		}
		items := make([]TypedValue, rv.Len())
		for i := range items {
			items[i] = w.typed(rv.Index(i).Interface())
		}
		return TypedValue{Kind: "array", Items: items}
	case reflect.Array:
		items := make([]TypedValue, rv.Len())
		for i := range items {
			items[i] = w.typed(rv.Index(i).Interface())
		}
		return TypedValue{Kind: "array", Items: items}
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			fields := make(map[string]TypedValue, rv.Len())
			iter := rv.MapRange()
			for iter.Next() {
				fields[iter.Key().String()] = w.typed(iter.Value().Interface())
			}
			return TypedValue{Kind: "object", Fields: fields}
		}
	case reflect.Struct:
		if displayStruct(rv.Type()) {
			fields := make(map[string]TypedValue, rv.NumField())
			for i := 0; i < rv.NumField(); i++ {
				fields[rv.Type().Field(i).Name] = w.typed(rv.Field(i).Interface())
			}
			return TypedValue{Kind: "object", Fields: fields}
		}
	}
	text := renderValue(value)
	return TypedValue{Kind: "text", Text: &text, ScalarKind: rv.Type().String()}
}

// constFamily classifies a basic kind for constant coercion; "" = none.
func constFamily(k reflect.Kind) string {
	switch k {
	case reflect.Bool:
		return "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return "int"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.String:
		return "string"
	}
	return ""
}

// coerceConst converts want to got's type when want is of a predeclared
// default constant type, got is a same-family basic kind of a different type,
// and the conversion is lossless; otherwise returns want unchanged.
func coerceConst(got, want any) any {
	if got == nil || want == nil {
		return want
	}
	gt, wt := reflect.TypeOf(got), reflect.TypeOf(want)
	if gt == wt || wt.PkgPath() != "" {
		return want
	}
	switch wt {
	case reflect.TypeOf(false), reflect.TypeOf(0), reflect.TypeOf(int32(0)),
		reflect.TypeOf(0.0), reflect.TypeOf(""):
	default:
		return want
	}
	fam := constFamily(gt.Kind())
	if fam == "" || fam != constFamily(wt.Kind()) {
		return want
	}
	wv := reflect.ValueOf(want)
	// -1 becomes the largest unsigned number and comes back as -1.
	if wv.CanInt() && wv.Int() < 0 && reflect.Zero(gt).CanUint() {
		return want
	}
	cv := wv.Convert(gt)
	if cv.Convert(wt).Interface() != want {
		return want
	}
	return cv.Interface()
}

// Value records a bare fact for narration -- an intermediate or final value
// worth showing in the generated prose -- without itself asserting
// anything. v is canonically rendered via renderValue at call time (not
// lazily), so what gets narrated is exactly the value AS OF this call, never
// re-evaluated later.
func (s *Scenario) Value(key string, v any) {
	s.ensureWhen()
	s.steps = append(s.steps, Step{Kind: StepValue, Values: []ValueFact{{Key: key, Value: renderValue(v)}}})
}

// pairsToFacts converts an alternating key,value,... list into an ordered
// []ValueFact, canonically rendering each value via renderValue. Returns
// ok=false if kvPairs has odd length (a caller bug -- see Given's doc
// comment for why this is a hard failure, not a silent drop). A non-string
// key is rendered via renderValue rather than rejected outright,
// since Go's log/slog accepts this too and rejecting it would make Given
// pickier than the convention it deliberately mirrors -- but the common,
// expected case is a string literal key.
func pairsToFacts(kvPairs []any) ([]ValueFact, bool) {
	if len(kvPairs)%2 != 0 {
		return nil, false
	}
	facts := make([]ValueFact, 0, len(kvPairs)/2)
	for i := 0; i < len(kvPairs); i += 2 {
		key := renderValue(kvPairs[i])
		facts = append(facts, ValueFact{Key: key, Value: renderValue(kvPairs[i+1])})
	}
	return facts, true
}

// renderValue canonically renders v to a deterministic string, closing the
// three hazards the scenario-spec design names by name
// (map-order, float-format, addresses):
//
//   - map-order: a map[K]V value has its keys sorted (by their %v
//     rendering) before rendering "k1:v1, k2:v2, ..." -- Go's own %v on a
//     map already sorts keys as of Go 1.12+ for BUILT-IN fmt verbs, but this
//     function does not rely on that fmt-internal behavior remaining true
//     forever; it sorts explicitly via reflection so the guarantee lives in
//     THIS package's own contract, not an incidental fmt implementation
//     detail this package happens to depend on.
//   - float format: a float32/float64 is rendered via strconv.FormatFloat
//     with the 'g' verb and -1 precision (shortest round-trippable decimal
//     representation) rather than %v's default %g-with-implementation-
//     chosen-precision, so the same float64 value renders identically
//     regardless of which Go version or platform produced it.
//   - addresses: a pointer is DEREFERENCED and its pointee rendered
//     recursively (never rendered as "0xc000...", which changes every
//     process run and would make two otherwise-identical scenario runs
//     produce different artifact bytes); a nil pointer renders as the
//     literal "<nil>". error values render via .Error() (not %v's default,
//     which for a *fmt.wrapError etc. already calls Error() but this makes
//     the choice explicit rather than incidental).
//
// Anything else (string, bool, int*, uint*, a struct/slice with no pointer/
// float inside) falls through to fmt.Sprintf("%v", v), which is already
// deterministic for those kinds.
func renderValue(v any) string { return (&walk{}).render(v) }

// cycleText stands where a value leads back to one it is inside of.
const cycleText = "<cycle>"

// walk remembers the pointers, maps and slices it is inside of.
type walk struct{ inside []visit }

// enter is false when rv is already being walked; leave ends it.
func (w *walk) enter(rv reflect.Value) (leave func(), ok bool) {
	switch rv.Kind() {
	case reflect.Ptr:
	case reflect.Map, reflect.Slice:
		if rv.Len() == 0 {
			return func() {}, true
		}
	default:
		return func() {}, true
	}
	at := visit{a: rv.Pointer(), t: rv.Type()}
	if rv.Kind() == reflect.Slice {
		at.n = rv.Len()
	}
	if slices.Contains(w.inside, at) {
		return nil, false
	}
	w.inside = append(w.inside, at)
	return func() { w.inside = w.inside[:len(w.inside)-1] }, true
}

func (w *walk) render(v any) string {
	if v == nil {
		return "<nil>"
	}
	switch typed := v.(type) {
	case TypedValue:
		return renderTypedValue(cloneTypedValue(typed))
	case *TypedValue:
		if typed == nil {
			return "<nil>"
		}
		return renderTypedValue(cloneTypedValue(*typed))
	}
	if err, ok := v.(error); ok && !nilPointer(v) {
		return err.Error()
	}
	rv := reflect.ValueOf(v)
	leave, ok := w.enter(rv)
	if !ok {
		return cycleText
	}
	defer leave()
	switch rv.Kind() {
	case reflect.Ptr:
		if rv.IsNil() {
			return "<nil>"
		}
		return w.render(rv.Elem().Interface())
	case reflect.Float32:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	case reflect.Map:
		return w.renderMap(rv)
	case reflect.Struct:
		if displayStruct(rv.Type()) {
			return w.renderStruct(rv)
		}
		if printsAddress(rv, 0) {
			return w.raw(rv)
		}
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return w.raw(rv)
	case reflect.Slice, reflect.Array:
		if elem := rv.Type().Elem(); displayStruct(elem) || (elem.Kind() == reflect.Ptr && displayStruct(elem.Elem())) || printsAddress(rv, 0) {
			parts := make([]string, rv.Len())
			for i := range parts {
				parts[i] = w.render(rv.Index(i).Interface())
			}
			return "[" + strings.Join(parts, " ") + "]"
		}
	}
	return fmt.Sprintf("%v", v)
}

// raw reads like %v, with pointers followed and cycles cut: for a struct that hides
// fields and for what such a field holds. Only the bits of that may be read, so a
// hidden value does not write its own text, as with fmt.
func (w *walk) raw(rv reflect.Value) string {
	leave, ok := w.enter(rv)
	if !ok {
		return cycleText
	}
	defer leave()
	piece := func(rv reflect.Value) string {
		if rv.CanInterface() {
			return w.render(rv.Interface())
		}
		return w.raw(rv)
	}
	switch rv.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	case reflect.Complex64, reflect.Complex128:
		return fmt.Sprint(rv.Complex())
	case reflect.String:
		return rv.String()
	case reflect.Map:
		return w.renderMapOf(rv, piece)
	case reflect.Struct, reflect.Slice, reflect.Array:
		open, end, count, at := "[", "]", 0, rv.Index
		if rv.Kind() == reflect.Struct {
			open, end, count, at = "{", "}", rv.NumField(), rv.Field
		} else {
			count = rv.Len()
		}
		parts := make([]string, count)
		for i := range parts {
			parts[i] = piece(at(i))
		}
		return open + strings.Join(parts, " ") + end
	}
	if rv.IsNil() {
		return "<nil>"
	}
	switch rv.Kind() {
	case reflect.Ptr:
		if rv.Type() == reflect.TypeOf((*time.Location)(nil)) {
			return rv.Elem().FieldByName("name").String()
		}
		return piece(rv.Elem())
	case reflect.Interface:
		return piece(rv.Elem())
	}
	return rv.Type().String() // a function or a channel has nothing else to show
}

var (
	formatterType = reflect.TypeOf((*fmt.Formatter)(nil)).Elem()
	stringerType  = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	errorType     = reflect.TypeOf((*error)(nil)).Elem()
)

// printsAddress reports whether %v would show a pointer inside rv as an address,
// or never end because rv holds itself.
func printsAddress(rv reflect.Value, depth int) bool {
	if depth > 100 {
		return true
	}
	// What a hidden field holds does not get to write its own text.
	if rv.Kind() != reflect.Interface && rv.CanInterface() && writesOwnText(rv.Type()) {
		return false
	}
	switch rv.Kind() {
	case reflect.Ptr, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return !rv.IsNil()
	case reflect.Interface:
		return !rv.IsNil() && printsAddress(rv.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if printsAddress(rv.Index(i), depth+1) {
				return true
			}
		}
	case reflect.Map:
		for i := rv.MapRange(); i.Next(); {
			if printsAddress(i.Key(), depth+1) || printsAddress(i.Value(), depth+1) {
				return true
			}
		}
	case reflect.Struct:
		for i := 0; i < rv.NumField(); i++ {
			if printsAddress(rv.Field(i), depth+1) {
				return true
			}
		}
	}
	return false
}

func writesOwnText(t reflect.Type) bool {
	return t.Implements(formatterType) || t.Implements(stringerType) || t.Implements(errorType)
}

// displayStruct reports whether values of t render field by field: a struct
// with at least one field, every field exported, and no Format, String or
// Error method of its own. Such a value renders as {Name:value Other:value}
// in declaration order, each value through renderValue (pointers followed,
// floats shortest, maps sorted), and its typed form is an object keyed by
// field name, so an input like WithInput(Transfer{From: 1, To: 2}) shows what
// went in. Every field is shown, so field-wise equality is as strict as the
// old %v text. A struct with an unexported field, or one that chose its own
// text, keeps fmt's rendering.
func displayStruct(t reflect.Type) bool {
	if t.Kind() != reflect.Struct || t.NumField() == 0 {
		return false
	}
	if writesOwnText(t) {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if !t.Field(i).IsExported() {
			return false
		}
	}
	return true
}

func (w *walk) renderStruct(rv reflect.Value) string {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < rv.NumField(); i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(rv.Type().Field(i).Name)
		b.WriteByte(':')
		b.WriteString(w.render(rv.Field(i).Interface()))
	}
	b.WriteByte('}')
	return b.String()
}

// errorMatches reports whether got is an error that wraps the non-nil error
// want (errors.Is), so a sentinel matches the same sentinel returned with
// added context.
func errorMatches(got, want any) bool {
	target, ok := want.(error)
	if !ok || target == nil {
		return false
	}
	actual, ok := got.(error)
	return ok && actual != nil && wraps(actual, target, &unwrapping{left: unwrapLimit})
}

// unwrapLimit ends a chain of errors that makes a new link each time.
const unwrapLimit = 10000

type unwrapping struct {
	met  map[visit]bool
	left int
}

// wraps is errors.Is, which never returns for an error that wraps itself.
func wraps(err, target error, seen *unwrapping) bool {
	for err != nil && seen.left > 0 {
		seen.left--
		if rv := reflect.ValueOf(err); rv.Kind() == reflect.Ptr {
			at := visit{a: rv.Pointer(), t: rv.Type()}
			if seen.met[at] {
				return false
			}
			if seen.met == nil {
				seen.met = map[visit]bool{}
			}
			seen.met[at] = true
		}
		if reflect.TypeOf(target).Comparable() && err == target {
			return true
		}
		if own, ok := err.(interface{ Is(error) bool }); ok && own.Is(target) {
			return true
		}
		switch outer := err.(type) {
		case interface{ Unwrap() error }:
			err = outer.Unwrap()
		case interface{ Unwrap() []error }:
			for _, inner := range outer.Unwrap() {
				if wraps(inner, target, seen) {
					return true
				}
			}
			return false
		default:
			return false
		}
	}
	return false
}

func renderTypedValue(value TypedValue) string {
	switch value.Kind {
	case "text":
		if value.Text == nil {
			return "<absent>"
		}
		return *value.Text
	case "bytes":
		return "base64:" + value.Bytes
	case "bool":
		if value.Bool == nil {
			return "<absent>"
		}
		return strconv.FormatBool(*value.Bool)
	case "integer":
		if value.Integer == "" {
			return "<absent>"
		}
		return value.Integer
	case "float":
		bits, err := strconv.ParseUint(value.FloatBits, 16, 64)
		if err != nil {
			return "float-bits:" + value.FloatBits
		}
		return strconv.FormatFloat(math.Float64frombits(bits), 'g', -1, 64)
	case "object":
		keys := make([]string, 0, len(value.Fields))
		for key := range value.Fields {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteByte('{')
		for i, key := range keys {
			if i != 0 {
				b.WriteString(", ")
			}
			b.WriteString(key)
			b.WriteByte(':')
			b.WriteString(renderTypedValue(value.Fields[key]))
		}
		b.WriteByte('}')
		return b.String()
	case "array":
		var b strings.Builder
		b.WriteByte('[')
		for i := range value.Items {
			if i != 0 {
				b.WriteString(", ")
			}
			b.WriteString(renderTypedValue(value.Items[i]))
		}
		b.WriteByte(']')
		return b.String()
	case "null":
		return "<nil>"
	case "diagnostic":
		if value.Diagnostic == nil {
			return "diagnostic:<absent>"
		}
		var b strings.Builder
		b.WriteString(value.Diagnostic.Code)
		if value.Diagnostic.Class != nil {
			b.WriteString(" class=")
			b.WriteString(*value.Diagnostic.Class)
		}
		if value.Diagnostic.Reason != nil {
			b.WriteString(" reason=")
			b.WriteString(*value.Diagnostic.Reason)
		}
		if value.Diagnostic.Line != nil {
			b.WriteString(" line=")
			b.WriteString(strconv.Itoa(*value.Diagnostic.Line))
		}
		if value.Diagnostic.Span != nil {
			b.WriteString(" span=")
			b.WriteString(strconv.Itoa(value.Diagnostic.Span.Start))
			b.WriteByte(':')
			b.WriteString(strconv.Itoa(value.Diagnostic.Span.End))
		}
		return b.String()
	default:
		return value.Kind
	}
}

// renderMap renders a reflect.Value of Kind Map deterministically: every key
// is rendered via renderValue, the (renderedKey, renderedValue) pairs are
// sorted by renderedKey, then joined as "k1:v1, k2:v2, ...". Sorting by the
// RENDERED key string (not the raw key, which may not even be orderable --
// e.g. a struct key) is what makes this total for any map key type Go
// allows (comparable, but not necessarily ordered).
func (w *walk) renderMap(rv reflect.Value) string {
	return w.renderMapOf(rv, func(part reflect.Value) string { return w.render(part.Interface()) })
}

func (w *walk) renderMapOf(rv reflect.Value, part func(reflect.Value) string) string {
	type entry struct{ k, v string }
	entries := make([]entry, 0, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		entries = append(entries, entry{
			k: part(iter.Key()),
			v: part(iter.Value()),
		})
	}
	// Different keys may read alike (1 and "1"); their values then decide.
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].k < entries[j].k || entries[i].k == entries[j].k && entries[i].v < entries[j].v
	})
	out := "map["
	for i, e := range entries {
		if i > 0 {
			out += " "
		}
		out += e.k + ":" + e.v
	}
	out += "]"
	return out
}

// compile-time assertion that *testing.T satisfies T -- if the standard
// library ever changes Helper/Errorf/Fatalf's signatures this file fails to
// build instead of failing mysteriously at a real call site.
var _ T = (*testing.T)(nil)

// compile-time assertion that *testing.T also satisfies recordT -- a real
// test always supports record-mode; only this package's own fakeT double
// (hotamspec_test.go) deliberately does not.
var _ recordT = (*testing.T)(nil)

// Evidence is an executed method result. Holds consumes it without executing
// the supporting method again.
type Evidence struct {
	Subject      string
	Value        string
	Passed       bool
	Observations []Observation
	Input        string
	HasInput     bool
	Context      *ArtifactContext
	Case         *CaseContext
	CaseInput    *TypedValue
	CaseExpected *TypedValue

	hasExpectation bool
	want           bool
	isOption       bool
	hasContext     bool
	hasCase        bool
	rawInput       *TypedValue
	hasTolerance   bool
	tolerance      float64
}

// mode is "rule" for an example of a rule, "" for any other.
func (e Evidence) mode() string {
	if e.Case != nil {
		return "rule"
	}
	return ""
}

// EvidenceOption shares the Evidence carrier so Holds can consume execution
// evidence and options in one ordered argument list.
type EvidenceOption = Evidence

// Expect overrides Holds' default expected predicate value of true.
func Expect(want bool) Evidence { return Evidence{hasExpectation: true, want: want} }

// WithInput attaches the real input to a Fact or Holds observation.
func WithInput(input any) EvidenceOption {
	return Evidence{Input: renderValue(input), HasInput: true, isOption: true, rawInput: typedValuePointer(input)}
}

// WithTolerance lets Fact accept a float result within ±tolerance of want,
// for amounts computed through floating point. Fact only, never with
// WithCase (a rule case compares exact typed values); the recorded expected
// value reads "want ± tolerance".
func WithTolerance(tolerance float64) EvidenceOption {
	return Evidence{isOption: true, hasTolerance: true, tolerance: tolerance}
}

// WithContext attaches explicitly supplied version/profile/target and producer
// metadata. Component declarations are copied and deterministically ordered;
// no component identity or measurement is inferred from process state.
func WithContext(ctx ArtifactContext) EvidenceOption {
	return Evidence{Context: copyArtifactContext(&ctx), hasContext: true, isOption: true}
}

// WithCase explicitly selects rule mode and supplies case metadata. The real
// test and input are recorder-derived; Expected may supply a shared root oracle.
func WithCase(ctx CaseContext) EvidenceOption {
	return Evidence{Case: cloneCaseContext(&ctx), hasCase: true, isOption: true}
}

func validateCaseContext(t T, caller string, ctx *CaseContext) bool {
	if ctx == nil || strings.TrimSpace(ctx.ID) == "" {
		t.Fatalf("hotamspec: %s: WithCase requires a non-empty case ID", caller)
		return false
	}
	rt, ok := t.(recordT)
	if !ok || strings.TrimSpace(rt.Name()) == "" {
		t.Fatalf("hotamspec: %s: WithCase requires a real test name from T.Name()", caller)
		return false
	}
	return true
}

// Fact executes a bound zero-argument value method once and asserts Eq
// semantics. Input and context are opt-in trailing values from WithInput and
// WithContext. WithCase selects rule mode: test/input derive from the real
// invocation, want remains this property's comparison expectation, and an
// optional CaseContext.Expected supplies the shared root oracle. A method may
// return Observed(value, comparisons...) to carry nested comparisons.
func Fact[V any](t T, method func() V, want any, options ...EvidenceOption) Evidence {
	t.Helper()
	subject, err := methodSubject(method)
	if err != nil {
		t.Fatalf("hotamspec: Fact: %v", err)
		return Evidence{}
	}
	var input string
	var hasInput bool
	var rawInput *TypedValue
	var ctx *ArtifactContext
	var caseContext *CaseContext
	caseSeen := false
	toleranceSeen, tolerance := false, 0.0
	for _, option := range options {
		if !option.isOption || option.hasExpectation {
			t.Fatalf("hotamspec: Fact: trailing values must be WithInput, WithContext, WithCase, or WithTolerance options")
			return Evidence{}
		}
		if option.hasTolerance {
			if toleranceSeen {
				t.Fatalf("hotamspec: Fact: duplicate tolerance")
				return Evidence{}
			}
			toleranceSeen, tolerance = true, option.tolerance
		}
		if option.HasInput {
			if hasInput {
				t.Fatalf("hotamspec: Fact: duplicate input")
				return Evidence{}
			}
			input, hasInput = option.Input, true
			rawInput = option.rawInput
		}
		if option.hasContext {
			if ctx != nil {
				t.Fatalf("hotamspec: Fact: duplicate context")
				return Evidence{}
			}
			ctx = option.Context
		}
		if option.hasCase {
			if caseSeen {
				t.Fatalf("hotamspec: Fact: duplicate case")
				return Evidence{}
			}
			caseSeen = true
			caseContext = option.Case
		}
	}
	if caseSeen && !validateCaseContext(t, "Fact", caseContext) {
		return Evidence{}
	}
	if toleranceSeen && caseSeen {
		t.Fatalf("hotamspec: Fact: WithTolerance applies to fact mode; a rule case compares exact typed values")
		return Evidence{}
	}
	if toleranceSeen && (math.IsNaN(tolerance) || math.IsInf(tolerance, 0) || tolerance < 0) {
		t.Fatalf("hotamspec: Fact: WithTolerance needs a finite non-negative tolerance, got %v", tolerance)
		return Evidence{}
	}

	result := method()
	got := any(result)
	var nested []Observation
	if carrier, ok := any(result).(observedCarrier); ok {
		got, nested = carrier.hotamObservation()
	}
	mode := "fact"
	if caseContext != nil {
		mode = "rule"
	}
	s := atomScenario(t, subject, mode)
	if caseContext != nil {
		s.caseContext = cloneCaseContext(caseContext)
		s.caseInput = rawInput
		if s.caseContext.Expected != nil {
			s.caseExpected = cloneTypedValuePointer(s.caseContext.Expected)
		} else {
			s.caseExpected = typedValuePointer(want)
		}
	}
	var passed bool
	var rendered, expected string
	if toleranceSeen {
		var ok bool
		passed, rendered, expected, ok = s.eqWithin(subject, got, want, tolerance)
		if !ok {
			return Evidence{}
		}
	} else {
		passed, rendered, expected = s.eq(subject, got, want)
	}
	eqObservation := s.steps[0].Observations[0]
	step := &s.steps[0]
	step.Subject, step.Value = subject, rendered
	step.Observations = cloneObservations(nested)
	if hasInput {
		step.Input, step.HasInput = input, true
	}
	step.Context = copyArtifactContext(ctx)
	if mode == "fact" {
		step.Exact = exactOf(got)
	}
	for i := range step.Observations {
		if !step.Observations[i].Passed {
			passed = false
			t.Errorf("hotamspec: nested comparison %q failed for %s: got %s, want %s", step.Observations[i].Name, subject, step.Observations[i].Actual, step.Observations[i].Expected)
		}
	}
	ownObservation := Observation{
		Name: subject, Input: input, Actual: rendered, Expected: expected, Passed: s.steps[0].Passed,
		RawInput: rawInput,
	}
	if caseContext != nil || hasTypedValue(got) || hasTypedValue(want) {
		ownObservation.RawActual = eqObservation.RawActual
		ownObservation.RawExpected = eqObservation.RawExpected
		if ownObservation.RawActual == nil {
			ownObservation.RawActual = typedValuePointer(got)
		}
		if ownObservation.RawExpected == nil {
			ownObservation.RawExpected = typedValuePointer(want)
		}
	}
	// The audit compares a rule case's typed values exactly, so a wrapped
	// error that eq accepts must fail here too.
	if caseContext != nil && ownObservation.Passed && !equalTypedValues(ownObservation.RawActual, ownObservation.RawExpected) {
		ownObservation.Passed, passed = false, false
		t.Errorf("hotamspec: Fact(%s) failed: a rule case compares exact typed values: got %s, want %s", subject, rendered, expected)
	}
	step.Observations = append(step.Observations, ownObservation)
	step.Passed = passed
	observations := cloneObservations(step.Observations)
	return Evidence{
		Subject: subject, Value: rendered, Passed: passed, Observations: observations,
		Input: input, HasInput: hasInput, Context: copyArtifactContext(ctx),
		Case: cloneCaseContext(s.caseContext), CaseInput: cloneTypedValuePointer(s.caseInput),
		CaseExpected: cloneTypedValuePointer(s.caseExpected),
	}
}

// exactOf is the digest of a list, map or struct: as text, the borders of its items
// are lost. Any other value reads as what it is.
func exactOf(value any) string {
	typed := typedValue(value)
	if typed.Kind != "array" && typed.Kind != "object" {
		return ""
	}
	data, err := json.Marshal(typed)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

// Holds executes a bound predicate once and records already executed evidence.
// WithCase selects rule mode: Expect remains the predicate comparison value,
// while CaseContext.Expected optionally supplies a shared root oracle.
func Holds(t T, predicate func() bool, evidence ...Evidence) Evidence {
	t.Helper()
	subject, err := methodSubject(predicate)
	if err != nil {
		t.Fatalf("hotamspec: Holds: %v", err)
		return Evidence{}
	}
	want, seen := true, false
	var input string
	var hasInput bool
	var rawInput *TypedValue
	var ctx *ArtifactContext
	var caseContext *CaseContext
	caseSeen := false
	for _, e := range evidence {
		if e.hasExpectation {
			if seen {
				t.Fatalf("hotamspec: Holds: duplicate expectation")
				return Evidence{}
			}
			want, seen = e.want, true
		}
		if e.isOption {
			if e.hasTolerance {
				t.Fatalf("hotamspec: Holds: WithTolerance applies to Fact only")
				return Evidence{}
			}
			if e.HasInput {
				if hasInput {
					t.Fatalf("hotamspec: Holds: duplicate input")
					return Evidence{}
				}
				input, hasInput = e.Input, true
				rawInput = e.rawInput
			}
			if e.hasContext {
				if ctx != nil {
					t.Fatalf("hotamspec: Holds: duplicate context")
					return Evidence{}
				}
				ctx = e.Context
			}
			if e.hasCase {
				if caseSeen {
					t.Fatalf("hotamspec: Holds: duplicate case")
					return Evidence{}
				}
				caseSeen = true
				caseContext = e.Case
			}
		}
	}
	if caseSeen && !validateCaseContext(t, "Holds", caseContext) {
		return Evidence{}
	}
	got := predicate()
	rendered := strconv.FormatBool(got)
	expected := strconv.FormatBool(want)
	passed := got == want
	mode := "holds"
	if caseContext != nil {
		mode = "rule"
	}
	s := atomScenario(t, subject, mode)
	if caseContext != nil {
		s.caseContext = cloneCaseContext(caseContext)
		s.caseInput = rawInput
		if s.caseContext.Expected != nil {
			s.caseExpected = cloneTypedValuePointer(s.caseContext.Expected)
		} else {
			s.caseExpected = typedValuePointer(want)
		}
	}
	ownObservation := Observation{
		Name: subject, Input: input, Actual: rendered, Expected: expected, Passed: passed,
		RawInput: rawInput,
	}
	if caseContext != nil {
		ownObservation.RawActual = typedValuePointer(got)
		ownObservation.RawExpected = typedValuePointer(want)
	}
	s.steps = append(s.steps, Step{
		Kind: StepThen, Desc: subject + " " + rendered, Subject: subject, Value: rendered,
		Passed: passed, Input: input, HasInput: hasInput, Expected: expected, HasExpected: true,
		Observations: []Observation{ownObservation}, Context: copyArtifactContext(ctx),
	})
	observations := []Observation{ownObservation}
	for _, e := range evidence {
		if e.hasExpectation || e.isOption {
			continue
		}
		if e.Subject == "" || !e.Passed {
			passed = false
		}
		s.steps = append(s.steps, Step{
			Kind: StepValue, Desc: e.Subject + " " + e.Value, Subject: e.Subject,
			Value: e.Value, Passed: e.Passed, Input: e.Input, HasInput: e.HasInput,
			Observations: cloneObservations(e.Observations), Context: copyArtifactContext(e.Context),
			Mode: e.mode(),
		})
		observations = append(observations, e.Observations...)
	}
	s.steps[0].Passed = passed
	if !passed {
		t.Errorf("hotamspec: Holds(%s) failed: got %t, want %t, supporting evidence must pass", subject, got, want)
	}
	if caseContext != nil || rawInput != nil || observationsHaveRawValues(observations) {
		observations = cloneObservations(observations)
	}
	return Evidence{
		Subject: subject, Value: rendered, Passed: passed, Observations: observations,
		Input: input, HasInput: hasInput, Context: copyArtifactContext(ctx),
		Case: cloneCaseContext(s.caseContext), CaseInput: cloneTypedValuePointer(s.caseInput),
		CaseExpected: cloneTypedValuePointer(s.caseExpected),
	}
}

func atomScenario(t T, subject, mode string) *Scenario {
	methodAt := strings.LastIndexByte(subject, '.')
	receiverAt := strings.LastIndexByte(subject[:methodAt], '.')
	reqID := "R-" + atomKebab(subject[receiverAt+1:methodAt]) + "-" + atomKebab(subject[methodAt+1:])
	s := &Scenario{t: t, reqID: reqID, mode: mode}
	s.record()
	return s
}

func methodSubject(method any) (string, error) {
	v := reflect.ValueOf(method)
	if !v.IsValid() || v.Kind() != reflect.Func || v.IsNil() {
		return "", fmt.Errorf("expected a bound method")
	}
	fn := runtime.FuncForPC(v.Pointer())
	if fn == nil {
		return "", fmt.Errorf("method has no runtime name")
	}
	return normalizeMethodName(fn.Name())
}

func normalizeMethodName(name string) (string, error) {
	if !strings.HasSuffix(name, "-fm") {
		return "", fmt.Errorf("%q is not a bound method", name)
	}
	name = strings.TrimSuffix(name, "-fm")
	var b strings.Builder
	depth := 0
	for _, r := range name {
		if r == '[' {
			depth++
			continue
		}
		if r == ']' {
			depth--
			continue
		}
		if depth == 0 && r != '(' && r != ')' && r != '*' {
			b.WriteRune(r)
		}
	}
	name = b.String()
	last := strings.LastIndexByte(name, '.')
	if last < 0 {
		return "", fmt.Errorf("%q has no method", name)
	}
	receiver := strings.LastIndexByte(name[:last], '.')
	if receiver < strings.LastIndexByte(name[:last], '/') || receiver < 0 {
		return "", fmt.Errorf("%q has no receiver", name)
	}
	if depth != 0 {
		return "", fmt.Errorf("%q is not a named method", name)
	}
	return name, nil
}

func atomKebab(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) || unicode.IsDigit(runes[i-1]) || (i+1 < len(runes) && unicode.IsLower(runes[i+1]))) {
			b.WriteByte('-')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
