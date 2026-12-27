package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

const previewNavigationMapVersion = 1

// A separate opt-in sidecar preserves the original v1/v2/v3 edit map and its
// integrity bytes. It is only an initial scroll target, never edit authority.
type previewNavigationMap struct {
	Version         int                      `json:"version"`
	Name            string                   `json:"name"`
	Mode            string                   `json:"mode"`
	BuildProfile    string                   `json:"buildProfile"`
	SourceSHA256    string                   `json:"sourceSHA256"`
	PlistSHA256     string                   `json:"plistSHA256"`
	ActionCount     int                      `json:"actionCount"`
	Document        *mobileDocumentContext   `json:"document,omitempty"`
	InitialAction   *previewNavigationAction `json:"initialAction,omitempty"`
	IntegritySHA256 string                   `json:"integritySHA256"`
}

type previewNavigationAction struct {
	Reason           string `json:"reason"`
	ActionIndex      int    `json:"actionIndex"`
	ActionIdentifier string `json:"actionIdentifier"`
	CallStart        int    `json:"callStart"`
	CallEnd          int    `json:"callEnd"`
	// Exclusive end of the explicitly emitted generated prefix.
	GeneratedPrefixEnd int                        `json:"generatedPrefixEnd"`
	Function           previewSourceFunctionOwner `json:"function"`
}

type previewNavigationActionIdentity struct {
	parameters map[string]any
	identifier string
	encoded    []byte
}

type previewNavigationCandidate struct {
	origin     backend.FunctionNavigationOrigin
	prefix     []previewNavigationActionIdentity
	parameters map[string]any
	identifier string
	active     bool
	complete   bool
	valid      bool
}

func validatePreviewNavigationRequest(version, sourceMapVersion int, mode string) error {
	if version == 0 {
		return nil
	}
	if version != previewNavigationMapVersion || sourceMapVersion != functionPreviewSourceMapVersion ||
		strings.ToLower(strings.TrimSpace(mode)) != "v2" {
		return fmt.Errorf("PREVIEW_NAVIGATION_MAP_VERSION_INVALID: version 1 requires explicit v2 mode and source map version 3")
	}
	return nil
}

func (s *CanonicalBackendSession) BeginFunctionNavigationPrefix() {
	// Lowering calls this explicitly before emitting its dispatcher. If any
	// earlier native action exists, this whole prefix has not been witnessed.
	s.previewNavigationPrefix = s.previewNavigationEnabled && !s.hasRawWorkflow &&
		len(s.shortcut.WFWorkflowActions) == 0
}

func (s *CanonicalBackendSession) BeginFunctionNavigationBody(origin backend.FunctionNavigationOrigin) {
	if !s.previewNavigationPrefix || s.previewNavigation != nil {
		return
	}
	s.previewNavigationPrefix = false // one attempt, never a later fallback
	candidate := &previewNavigationCandidate{origin: origin, active: true, valid: true}
	actions := s.shortcut.WFWorkflowActions
	types := shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	for index, action := range actions {
		parameters := action.WFWorkflowActionParameters
		if parameters == nil {
			candidate.valid = false
			break
		}
		// Pin the finalizer's expected bytes before the body can change the
		// dispatcher. The original map identity remains independently bound.
		var expected any = parameters
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.conditional" && !nativeCondition(actions, s.exactActionParams, index) {
			expected, _ = convertComparisonCondition(types, parameters, func(string) {})
		}
		encoded, err := json.Marshal(expected)
		if err != nil {
			candidate.valid = false
			break
		}
		candidate.prefix = append(candidate.prefix, previewNavigationActionIdentity{
			parameters: parameters, identifier: action.WFWorkflowActionIdentifier, encoded: encoded,
		})
	}
	s.previewNavigation = candidate
}

func (s *CanonicalBackendSession) EndFunctionNavigationBody() {
	if candidate := s.previewNavigation; candidate != nil && candidate.active {
		candidate.active = false
		candidate.complete = true
	}
}

func (s *CanonicalBackendSession) rememberPreviewNavigationCall(call backend.ResolvedCall, parameters map[string]any, identifier string) {
	candidate := s.previewNavigation
	if candidate == nil || !candidate.active || !candidate.valid {
		return
	}
	origin := call.VisualSourceOrigin
	// A materialized argument, expanded macro or preceding native append
	// prevents the exact ordinary call from being the boundary's first action.
	if origin == nil || origin.CallSpan != candidate.origin.CallSpan || parameters == nil ||
		len(s.shortcut.WFWorkflowActions) != len(candidate.prefix)+1 || candidate.parameters != nil {
		candidate.valid = false
		return
	}
	candidate.parameters, candidate.identifier = parameters, identifier
}

func navigationParameterIdentity(parameters map[string]any) uintptr {
	if parameters == nil {
		return 0
	}
	return reflect.ValueOf(parameters).Pointer()
}

func navigationSourceRange(content string, start, end int) bool {
	return start >= 0 && start < end && end <= len(content) &&
		(start == len(content) || utf8.RuneStart(content[start])) &&
		(end == len(content) || utf8.RuneStart(content[end]))
}

func (s *CanonicalBackendSession) finalizePreviewNavigationMap(filePath, content string, profile BuildProfile, plistBytes []byte) previewNavigationMap {
	result := previewNavigationMap{Version: previewNavigationMapVersion,
		Name: strings.TrimSuffix(filePath, ".cherri"), Mode: "v2", BuildProfile: string(profile),
		SourceSHA256: previewBytesSHA([]byte(content)), PlistSHA256: previewBytesSHA(plistBytes),
		ActionCount: len(s.shortcut.WFWorkflowActions)}
	result.InitialAction = s.finalizePreviewNavigationAction(filePath, content)
	result.IntegritySHA256 = previewNavigationIntegrity(result)
	return result
}

func (s *CanonicalBackendSession) finalizePreviewNavigationAction(filePath, content string) *previewNavigationAction {
	candidate := s.previewNavigation
	if !s.previewNavigationEnabled || s.hasRawWorkflow || candidate == nil ||
		!candidate.valid || !candidate.complete || candidate.active || candidate.parameters == nil {
		return nil
	}
	count := len(candidate.prefix)
	actions := s.shortcut.WFWorkflowActions
	if count <= 0 || count >= len(actions) {
		return nil
	}
	call, declaration := candidate.origin.CallSpan, candidate.origin.DeclarationSpan
	if call.Document != source.DocumentID(filePath) || declaration.Document != call.Document ||
		!navigationSourceRange(content, call.Start.ByteOffset, call.End.ByteOffset) ||
		!navigationSourceRange(content, declaration.Start.ByteOffset, declaration.End.ByteOffset) ||
		declaration.Start.ByteOffset > call.Start.ByteOffset || declaration.End.ByteOffset < call.End.ByteOffset ||
		candidate.origin.FunctionName == "" {
		return nil
	}
	identities := make(map[uintptr]int, len(actions))
	for _, action := range actions {
		identities[navigationParameterIdentity(action.WFWorkflowActionParameters)]++
	}
	for index, expected := range candidate.prefix {
		actual := actions[index]
		identity := navigationParameterIdentity(actual.WFWorkflowActionParameters)
		if identity == 0 || identities[identity] != 1 ||
			identity != navigationParameterIdentity(expected.parameters) ||
			actual.WFWorkflowActionIdentifier != expected.identifier {
			return nil
		}
		encoded, err := json.Marshal(actual.WFWorkflowActionParameters)
		if err != nil || !bytes.Equal(encoded, expected.encoded) {
			return nil
		}
	}
	target := actions[count]
	identity := navigationParameterIdentity(target.WFWorkflowActionParameters)
	if identity == 0 || identities[identity] != 1 ||
		identity != navigationParameterIdentity(candidate.parameters) ||
		target.WFWorkflowActionIdentifier != candidate.identifier {
		return nil
	}
	return &previewNavigationAction{Reason: "function-dispatch",
		ActionIndex: count, GeneratedPrefixEnd: count, ActionIdentifier: candidate.identifier,
		CallStart: call.Start.ByteOffset, CallEnd: call.End.ByteOffset,
		Function: previewSourceFunctionOwner{Name: candidate.origin.FunctionName,
			DeclarationStart: declaration.Start.ByteOffset, DeclarationEnd: declaration.End.ByteOffset}}
}

// Integrity uses length-prefixed UTF-8 fields rather than JSON encoder details.
// It detects accidental sidecar mutation, not the authenticity of a C caller.
func previewNavigationIntegrity(mapping previewNavigationMap) string {
	var encoded strings.Builder
	encoded.WriteString("CherriPreviewNavigation/v1\n")
	field := func(value string) {
		encoded.WriteString(strconv.Itoa(len(value)))
		encoded.WriteByte(':')
		encoded.WriteString(value)
	}
	number := func(value int) { field(strconv.Itoa(value)) }
	number(mapping.Version)
	field(mapping.Name)
	field(mapping.Mode)
	field(mapping.BuildProfile)
	field(mapping.SourceSHA256)
	field(mapping.PlistSHA256)
	number(mapping.ActionCount)
	if document := mapping.Document; document != nil {
		field("1")
		field(document.URI)
		field(document.DocumentID)
		field(strconv.FormatUint(document.Revision, 10))
		field(strconv.FormatUint(document.AssetRevision, 10))
	} else {
		field("0")
	}
	if anchor := mapping.InitialAction; anchor != nil {
		field("1")
		field(anchor.Reason)
		number(anchor.ActionIndex)
		field(anchor.ActionIdentifier)
		number(anchor.CallStart)
		number(anchor.CallEnd)
		number(anchor.GeneratedPrefixEnd)
		field(anchor.Function.Name)
		number(anchor.Function.DeclarationStart)
		number(anchor.Function.DeclarationEnd)
	} else {
		field("0")
	}
	return previewBytesSHA([]byte(encoded.String()))
}
