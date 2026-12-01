package main

// These tests keep BRG26's original stale-A/actual-B entry points. The live
// parent is opt-in and uses only the two unchanged built-in real providers.
// Offline observation controls use a local HTTP server with plain text bodies;
// they never synthesize a signed archive or claim Apple/native validation.
import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/electrikmilk/args-parser"
	"howett.net/plist"
)

const p15CompleteSigningMarker = "P15_NATIVE_COMPLETE_SIGNING"
const p15CompleteSigningSchema = "cherri-native-complete-signing/1"

func p15CompleteSigningBlob(raw []byte) map[string]any {
	return map[string]any{
		"base64": base64.StdEncoding.EncodeToString(raw),
		"sha256": p15NativeSigningSHA(raw), "bytes": len(raw),
	}
}

func p15CompleteSigningRows(log *signingPOSTObservationLog) ([]signingPOSTObservation, int) {
	log.mu.Lock()
	defer log.mu.Unlock()
	var rows = make([]signingPOSTObservation, len(log.rows))
	for i, row := range log.rows {
		row.RequestBody = bytes.Clone(row.RequestBody)
		row.ResponseBody = bytes.Clone(row.ResponseBody)
		rows[i] = row
	}
	return rows, log.dropped
}

func p15CompleteSigningUpload(protocol, contentType string, raw []byte) (p15BRG26Upload, error) {
	var upload p15BRG26Upload
	if len(raw) == 0 || len(raw) > signingObservationMaxRequest {
		return upload, errors.New("empty or oversized observed request")
	}
	if protocol == "multipart" {
		var mediaType, parameters, err = mime.ParseMediaType(contentType)
		if err != nil || mediaType != "multipart/form-data" || len(parameters) != 1 || parameters["boundary"] == "" {
			return upload, errors.New("observed multipart content type differs")
		}
		var boundary = parameters["boundary"]
		if !bytes.HasPrefix(raw, []byte("--"+boundary+"\r\n")) || !bytes.HasSuffix(raw, []byte("\r\n--"+boundary+"--\r\n")) {
			return upload, errors.New("multipart acquired a preamble or epilogue")
		}
		var reader = multipart.NewReader(bytes.NewReader(raw), boundary)
		var part, partErr = reader.NextPart()
		if partErr != nil {
			return upload, partErr
		}
		defer part.Close()
		if part.FormName() != "file" || part.FileName() == "" || len(part.Header) != 2 || part.Header.Get("Content-Type") != "application/octet-stream" {
			return upload, errors.New("observed multipart file identity differs")
		}
		upload.Name = part.FileName()
		upload.Bytes, err = io.ReadAll(part)
		if err != nil {
			return upload, err
		}
		if _, err := reader.NextPart(); err != io.EOF {
			return upload, errors.New("observed multipart has extra members or is incomplete")
		}
	} else if protocol == "json" {
		if contentType != "application/json" {
			return upload, errors.New("observed JSON content type differs")
		}
		var payload map[string]string
		if err := json.Unmarshal(raw, &payload); err != nil || len(payload) != 2 {
			return upload, errors.New("observed JSON envelope differs")
		}
		var name, hasName = payload["shortcutName"]
		var value, hasValue = payload["shortcut"]
		var canonical, err = json.Marshal(payload)
		if !hasName || !hasValue || err != nil || !bytes.Equal(canonical, raw) {
			return upload, errors.New("observed JSON has unknown, duplicate or noncanonical fields")
		}
		upload.Name, upload.Bytes = name, []byte(value)
	} else {
		return upload, errors.New("unknown original BRG26 protocol")
	}
	if len(upload.Bytes) == 0 || len(upload.Bytes) > 1<<20 {
		return upload, errors.New("empty or oversized original BRG26 upload")
	}
	return upload, nil
}

func p15CompleteSigningUploadError(upload p15BRG26Upload, protocol string, current []byte) error {
	var name = p15BRG26Name
	if protocol == "multipart" {
		name += ".shortcut"
	}
	if upload.Name != name || !bytes.Equal(upload.Bytes, current) {
		return errors.New("actual request did not carry the exact explicit B name and unsigned bytes")
	}
	return nil
}

func p15CompleteSigningResponseError(row signingPOSTObservation, signed []byte) error {
	if !row.BodiesComplete || row.ErrorType != "" || row.ResponseStatus != http.StatusOK || !row.ResponseURLMatchesTarget || !row.TLSVerified {
		return errors.New("real response identity, completeness or verified TLS is missing")
	}
	var target, err = url.Parse(row.TargetURL)
	if err != nil || target.Scheme != "https" || target.User != nil || row.TLSServerName != target.Hostname() {
		return errors.New("actual response TLS name differs from the original public target")
	}
	if len(signed) == 0 || len(signed) > signingObservationMaxResponse {
		return errors.New("actual signed result is empty or outside the observation bound")
	}
	if tier, err := ValidateSignedShortcutBytes(signed); err != nil || tier != TierAEA1HeaderPass {
		return errors.New("actual signing result has no complete structural AEA1 container")
	}
	if strings.Contains(strings.ToLower(row.ResponseContentType), "application/json") {
		var response struct {
			Success bool `json:"success"`
			File    struct {
				ContentBase64 string `json:"content_base64"`
				SignedSHA256  string `json:"signed_sha256"`
			} `json:"file"`
		}
		if err := json.Unmarshal(row.ResponseBody, &response); err != nil || !response.Success {
			return errors.New("actual provider JSON response is not successful")
		}
		var decoded, err = base64.StdEncoding.DecodeString(response.File.ContentBase64)
		if err != nil || !bytes.Equal(decoded, signed) {
			return errors.New("returned AEA1 differs from the original provider response")
		}
		if response.File.SignedSHA256 != "" && !strings.EqualFold(strings.TrimSpace(response.File.SignedSHA256), p15NativeSigningSHA(signed)) {
			return errors.New("provider checksum differs from the returned AEA1")
		}
	} else if !bytes.Equal(row.ResponseBody, signed) {
		return errors.New("returned AEA1 differs from the original binary provider body")
	}
	return nil
}

func p15CompleteSigningSourcePins(t *testing.T) map[string]any {
	t.Helper()
	var pins = map[string]string{
		"p15_signing_explicit_joined_test.go":        "ec54d81c51bc51c2a7b96b48437f2362f8bb4f88e5f25fb113a55bfc952e8b01",
		"p15_native_explicit_signing_export_test.go": "53cbb3ce8bd3c0eceadba5b0e0ab310b03d584a9c4bfa9ccd6761bd812423c03",
		"mobile_compiler.go":                         "8eceebcb24e065560249ecfd0ecd54a26a270c7b56c81aefe4a8844167034003",
	}
	var result = map[string]any{}
	for name, expected := range pins {
		var raw, err = os.ReadFile(name)
		if err != nil || p15NativeSigningSHA(raw) != expected {
			t.Fatal("original signing authority changed", name, err)
		}
		result[name] = map[string]any{"sha256": expected, "bytes": len(raw)}
	}
	// The two actual implementation files are joined to the final source by the
	// external owner. They are recorded here without a self-referential pin.
	for _, name := range []string{"signing.go", "p15_native_complete_signing_test.go"} {
		var raw, err = os.ReadFile(name)
		if err != nil || len(raw) == 0 {
			t.Fatal("missing actual signing implementation", name, err)
		}
		result[name] = map[string]any{"sha256": p15NativeSigningSHA(raw), "bytes": len(raw)}
	}
	return result
}

func p15CompleteSigningLowerHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for _, c := range value {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func p15CompleteSigningEmit(t *testing.T, record map[string]any, observed *signingPOSTObservationLog) {
	t.Helper()
	var rows, dropped = p15CompleteSigningRows(observed)
	var attempts = make([]any, 0, len(rows))
	for index, row := range rows {
		var transport = "original_default"
		if !row.DefaultTransport {
			transport = "original_ipv4_fallback"
		}
		attempts = append(attempts, map[string]any{
			"index": index, "method": http.MethodPost, "targetURL": row.TargetURL,
			"transport": transport, "requestContentType": row.RequestContentType,
			"requestBody": p15CompleteSigningBlob(row.RequestBody), "requestBytesObserved": row.RequestBytes,
			"responseStatus": row.ResponseStatus, "responseContentType": row.ResponseContentType,
			"responseBody": p15CompleteSigningBlob(row.ResponseBody), "responseBytesObserved": row.ResponseBytes,
			"responseURLMatchesTarget": row.ResponseURLMatchesTarget,
			"tlsVerified":              row.TLSVerified, "tlsServerName": row.TLSServerName, "errorType": row.ErrorType,
			"startedUTC": row.StartedUTC.Format(time.RFC3339Nano), "finishedUTC": row.FinishedUTC.Format(time.RFC3339Nano),
			"bodyCopiesComplete": row.BodiesComplete,
		})
	}
	record["requestAttempts"] = attempts
	record["droppedObservations"] = dropped
	record["finishedUTC"] = time.Now().UTC().Format(time.RFC3339Nano)
	record["testFailed"] = t.Failed()
	if t.Failed() && record["status"] == "SIGNED_API_SUCCEEDED_NOT_NATIVE_ACCEPTED" {
		record["status"] = "TEST_FAILED_AFTER_SIGNING"
	}
	var encoded, err = json.Marshal(record)
	if err != nil {
		t.Error("cannot preserve original signing attempt", err)
		return
	}
	t.Logf("%s sha256=%s bytes=%d base64=%s", p15CompleteSigningMarker, p15NativeSigningSHA(encoded), len(encoded), base64.StdEncoding.EncodeToString(encoded))
}

func p15CompleteSigningOne(t *testing.T, mode, variant, nonce, compilerSource string, authorities map[string]any) {
	t.Helper()
	var api, protocol = "mobile", "multipart"
	if variant != "mobile" {
		var parts = strings.Split(variant, ".")
		if len(parts) != 2 {
			t.Fatal("invalid original signing variant")
		}
		api, protocol = parts[0], parts[1]
	}
	var service = hubSign()
	if protocol == "json" {
		service = routineHubSign()
	}
	if (protocol != "multipart" && protocol != "json") || (api != "bytes" && api != "file" && api != "mobile") {
		t.Fatal("unknown original signing route")
	}
	var target, targetErr = url.Parse(service.url)
	if targetErr != nil || target.Scheme != "https" || target.User != nil {
		t.Fatal("original built-in real provider is not a public HTTPS target")
	}
	var transport, ok = http.DefaultTransport.(*http.Transport)
	if !ok || (transport.TLSClientConfig != nil && transport.TLSClientConfig.InsecureSkipVerify) || signingHTTPTimeout != 45*time.Second {
		t.Fatal("original verified transport or original HTTP timeout has been replaced")
	}

	var a, initialB, directory, input, output = p15BRG26StaleState(t, mode)
	var before = p15DirectoryDigest(t, directory)
	var beforeJSON, beforeErr = json.Marshal(before)
	if beforeErr != nil {
		t.Fatal("cannot retain original directory observation", beforeErr)
	}
	if basename != "BRG26_STALE_A_NAME" || workflowName != "BRG26_STALE_A_WORKFLOW" ||
		filepath.Base(inputPath) != "A earlier.shortcut" || filepath.Base(outputPath) != "A stale output.shortcut" ||
		filepath.Base(input) != "B current unsigned.shortcut" || filepath.Base(output) != p15BRG26Name+".shortcut" {
		t.Fatal("original stale-A/explicit-B paths and names were not established")
	}
	var staleFile, staleErr = os.ReadFile(inputPath)
	if staleErr != nil || !bytes.Equal(staleFile, a) || bytes.Equal(a, initialB) {
		t.Fatal("actual earlier A was not retained", staleErr)
	}
	var currentFile, currentErr = os.ReadFile(input)
	if currentErr != nil || !bytes.Equal(currentFile, initialB) {
		t.Fatal("actual explicit B file differs", currentErr)
	}
	var existing, existingErr = os.ReadFile(output)
	if existingErr != nil || string(existing) != "BRG26_EXISTING_DESTINATION" {
		t.Fatal("original existing destination was not retained", existingErr)
	}
	var ambient, ambientErr = plist.Marshal(shortcut, plist.XMLFormat)
	if ambientErr != nil {
		t.Fatal(ambientErr)
	}
	var sourceA = []byte("text(" + fmt.Sprintf("%q", p15BRG26Earlier) + ")\n")
	var sourceB = []byte("text(" + fmt.Sprintf("%q", p15BRG26Current) + ")\n")
	var final = map[string]any{"kind": "Text", "presence": "one-item", "value": p15BRG26Current}
	if mode == "v2" {
		final = map[string]any{"kind": "None", "presence": "absent", "items": 0}
	}
	var parent = "TestBackendRecovery26MobileAfterSequentialCompilation"
	if api == "bytes" {
		parent = "TestBackendRecovery26ExplicitBytesAfterSequentialCompilation"
	} else if api == "file" {
		parent = "TestBackendRecovery26ExplicitFileAfterSequentialCompilation"
	}
	var record = map[string]any{
		"schema": p15CompleteSigningSchema, "requirement": "BRG26", "caseId": mode, "dialect": mode, "variant": variant,
		"buildProfile": "debug", "originalProductionTest": parent, "originalHelper": "p15BRG26StaleState",
		"originalGraphOracle": "p15BRG26NativeLiteral", "sourceAuthorityPath": "p15_signing_explicit_joined_test.go",
		"sourceAuthoritySha256": "ec54d81c51bc51c2a7b96b48437f2362f8bb4f88e5f25fb113a55bfc952e8b01",
		"sourceAuthorities":     authorities, "compilerSource": compilerSource, "processId": os.Getpid(), "attemptNonce": nonce,
		"api": api, "protocol": protocol, "serviceName": service.name, "serviceURL": service.url,
		"observationBoundary": "original doSigningPOST.runOnce", "httpRedirectChainObserved": false,
		"originalHTTPTimeoutSeconds": 45, "originalIPv4FallbackPreserved": true, "newRetryPolicy": false,
		"startedUTC": time.Now().UTC().Format(time.RFC3339Nano), "status": "INCOMPLETE",
		"staleStateCompileOrder": []string{"A", "B"}, "entrypointCompilesCurrentAgain": api == "mobile",
		"earlierName": "BRG26 A earlier", "currentName": p15BRG26Name,
		"earlierSource": p15CompleteSigningBlob(sourceA), "currentSource": p15CompleteSigningBlob(sourceB),
		"earlierUnsigned":        p15NativeSigningBlob(t, a, mode, p15BRG26Earlier),
		"initialCurrentUnsigned": p15NativeSigningBlob(t, initialB, mode, p15BRG26Current),
		"ambientUnsigned":        p15NativeSigningBlob(t, ambient, mode, p15BRG26Earlier),
		"ambientInputBasename":   filepath.Base(inputPath), "ambientOutputBasename": filepath.Base(outputPath),
		"ambientBasename": basename, "ambientWorkflowName": workflowName,
		"explicitInputBasename": filepath.Base(input), "explicitOutputBasename": filepath.Base(output),
		"existingDestination": string(existing), "staleAmbientVerifiedBeforeEntry": true,
		"directoryBefore": p15CompleteSigningBlob(beforeJSON),
		"expectedObservations": map[string]any{
			"intermediateText": p15BRG26Current, "finalReturn": final, "earlierTextForbidden": p15BRG26Earlier,
			"originalV2FallthroughPreserved": mode == "v2",
		},
		"liveSigningExecuted": false, "appleSignatureValidated": false,
		"shortcutImported": false, "nativeExecuted": false, "formalAcceptanceGranted": false,
	}
	var observed = &signingPOSTObservationLog{targetURL: service.url}
	if !signingPOSTObserver.CompareAndSwap(nil, observed) {
		t.Fatal("another signing observer owns this process")
	}
	defer func() {
		if !signingPOSTObserver.CompareAndSwap(observed, nil) {
			t.Error("signing observer ownership changed during the original entry point")
		}
		p15CompleteSigningEmit(t, record, observed)
	}()
	var current, signed []byte
	var err error
	current = initialB
	record["entrypointInvoked"] = true
	switch api {
	case "bytes":
		signed, err = SignShortcutBytes(&service, p15BRG26Name, current)
	case "file":
		args.Args["signing-server"] = service.url
		err = SignShortcut(input, output, "people-who-know-me")
		if err == nil {
			signed, err = os.ReadFile(output)
		}
	case "mobile":
		var result = compileForMobileMode(string(sourceB), p15BRG26Name, mode, true)
		if result.Name != p15BRG26Name || result.Mode != mode {
			t.Fatal("original mobile result name or dialect differs")
		}
		current, err = base64.StdEncoding.DecodeString(result.PlistBase64)
		if err == nil {
			p15BRG26NativeLiteral(t, current, mode, p15BRG26Current)
		}
		if err == nil && (!result.OK || result.Error != "") {
			record["entrypointDiagnostic"] = p15CompleteSigningBlob([]byte(result.Error))
			err = errors.New("original mobile signing returned failure")
		}
		if err == nil {
			signed, err = base64.StdEncoding.DecodeString(result.SignedBase64)
		}
	}
	record["currentUnsigned"] = p15CompleteSigningBlob(current)
	record["signedArtifact"] = p15CompleteSigningBlob(signed)
	var after = p15DirectoryDigest(t, directory)
	var afterJSON, afterErr = json.Marshal(after)
	if afterErr != nil {
		t.Fatal("cannot retain actual directory observation", afterErr)
	}
	record["directoryAfter"] = p15CompleteSigningBlob(afterJSON)
	if err != nil {
		record["entrypointErrorType"] = fmt.Sprintf("%T", err)
		if _, hasOriginalDiagnostic := record["entrypointDiagnostic"]; !hasOriginalDiagnostic {
			record["entrypointDiagnostic"] = p15CompleteSigningBlob([]byte(err.Error()))
		}
		record["status"] = "SIGNING_ENTRYPOINT_FAILED"
		p15RP43AssertSameFiles(t, directory, before)
		t.Fatal("actual original signing entry point failed; original response/diagnostic retained")
	}
	record["currentUnsigned"] = p15NativeSigningBlob(t, current, mode, p15BRG26Current)
	if http.DefaultTransport != transport || signingHTTPTimeout != 45*time.Second {
		t.Fatal("original transport or HTTP deadline changed during the actual entry point")
	}
	var rows, dropped = p15CompleteSigningRows(observed)
	if dropped != 0 || (len(rows) != 1 && len(rows) != 2) {
		t.Fatal("original signing attempts are missing, duplicated or outside the recorder bound")
	}
	for index, row := range rows {
		if row.TargetURL != service.url || !row.BodiesComplete || row.DefaultTransport != (index == 0) || row.FinishedUTC.Before(row.StartedUTC) {
			t.Fatal("actual signing request identity or original transport ordering differs")
		}
		var upload, decodeErr = p15CompleteSigningUpload(protocol, row.RequestContentType, row.RequestBody)
		if decodeErr != nil || p15CompleteSigningUploadError(upload, protocol, current) != nil {
			t.Fatal("original real request lost exact B bytes or public name", decodeErr)
		}
		if index < len(rows)-1 && row.ErrorType == "" {
			t.Fatal("extra signing attempt was not the original network-failure fallback")
		}
	}
	if err := p15CompleteSigningResponseError(rows[len(rows)-1], signed); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(currentFile, initialB) || !bytes.Equal(staleFile, a) {
		t.Fatal("owned source buffers changed")
	}
	if api == "file" {
		var actual, readErr = os.ReadFile(output)
		if readErr != nil || !bytes.Equal(actual, signed) {
			t.Fatal("actual signed file differs from the exact API output", readErr)
		}
		delete(before, filepath.Base(output))
		delete(after, filepath.Base(output))
		if !reflect.DeepEqual(before, after) {
			t.Fatal("explicit signing changed A, unsigned B or an unrelated sibling")
		}
		p15AssertNoSigningScratch(t, directory)
	} else {
		p15RP43AssertSameFiles(t, directory, before)
	}
	var tier, validationErr = ValidateSignedShortcutBytes(signed)
	if validationErr != nil || tier != TierAEA1HeaderPass {
		t.Fatal("actual result lost its structural AEA1 tier")
	}
	record["verificationTier"] = tier
	record["liveSigningExecuted"] = true
	record["sourceAndOriginalInputsPreserved"] = true
	record["onlyExplicitDestinationReplaced"] = api == "file"
	record["status"] = "SIGNED_API_SUCCEEDED_NOT_NATIVE_ACCEPTED"
}

func TestP15NativeCompleteSigningLive(t *testing.T) {
	var optIn = os.Getenv("CHERRI_NATIVE_COMPLETE_SIGNING")
	if optIn == "" {
		t.Skip("live BRG26 real signing is explicitly opt-in; no signing or native credit")
	}
	if optIn != "1" {
		t.Fatal("invalid live-signing opt-in")
	}
	var nonce = os.Getenv("CHERRI_NATIVE_COMPLETE_SIGNING_NONCE")
	var compilerSource = os.Getenv("CHERRI_NATIVE_COMPLETE_SIGNING_SOURCE")
	if !p15CompleteSigningLowerHex(nonce, 32) || !p15CompleteSigningLowerHex(compilerSource, 40) {
		t.Fatal("live signing requires a source-bound owner nonce and exact source SHA")
	}
	var authorities = p15CompleteSigningSourcePins(t)
	for _, mode := range []string{"v2", "legacy"} {
		for _, variant := range []string{"bytes.multipart", "bytes.json", "file.multipart", "file.json", "mobile"} {
			if !t.Run(mode+"/"+variant, func(t *testing.T) {
				p15CompleteSigningOne(t, mode, variant, nonce, compilerSource, authorities)
			}) {
				// Preserve the first actual failure. This loop supplies no provider
				// retry, substitute route or fabricated completion for later rows.
				return
			}
		}
	}
}

func TestP15SigningObservationPreservesTransport(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		fallback bool
		status   int
	}{
		{"first_attempt", false, http.StatusOK},
		{"ipv4_fallback", true, http.StatusOK},
		{"http_error_response", false, http.StatusServiceUnavailable},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var originalTransport = http.DefaultTransport
			var originalObserver = signingPOSTObserver.Load()
			var originalTimeout = signingHTTPTimeout
			if originalObserver != nil {
				t.Fatal("offline control found a foreign signing observer")
			}
			t.Cleanup(func() {
				http.DefaultTransport = originalTransport
				signingPOSTObserver.Store(originalObserver)
				if signingHTTPTimeout != originalTimeout {
					t.Error("observation changed the original HTTP timeout")
				}
			})
			var payload = []byte("P15_PUBLIC_OBSERVER_REQUEST_שלום")
			var responseBody = []byte("P15_PUBLIC_OBSERVER_RESPONSE_NOT_A_SIGNED_ARCHIVE")
			var mu sync.Mutex
			var uploads [][]byte
			var server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				var body, err = io.ReadAll(request.Body)
				if err != nil || request.Method != http.MethodPost || request.Header.Get("Content-Type") != "application/octet-stream" {
					t.Error("offline original request differs", err)
				}
				mu.Lock()
				uploads = append(uploads, bytes.Clone(body))
				mu.Unlock()
				w.Header().Set("Content-Type", "application/octet-stream")
				w.WriteHeader(scenario.status)
				_, _ = w.Write(responseBody)
			}))
			defer server.Close()
			var baseline []byte
			for _, enabled := range []bool{false, true} {
				var base, ok = originalTransport.(*http.Transport)
				if !ok {
					t.Fatal("original default transport type is unavailable")
				}
				var transport = base.Clone()
				if scenario.fallback {
					transport.DialContext = func(context.Context, string, string) (net.Conn, error) {
						return nil, errors.New("network is unreachable")
					}
				}
				http.DefaultTransport = transport
				var log = &signingPOSTObservationLog{targetURL: server.URL}
				signingPOSTObserver.Store(nil)
				if enabled {
					signingPOSTObserver.Store(log)
				}
				var response, body, err = doSigningPOST(server.URL, "application/octet-stream", payload)
				signingPOSTObserver.Store(nil)
				transport.CloseIdleConnections()
				if err != nil || response == nil || response.StatusCode != scenario.status || !bytes.Equal(body, responseBody) || http.DefaultTransport != transport {
					t.Fatalf("observer changed the actual original response/fallback: enabled=%v error=%v", enabled, err)
				}
				if !enabled {
					baseline = bytes.Clone(body)
					continue
				}
				if !bytes.Equal(body, baseline) {
					t.Fatal("enabled observation changed returned bytes")
				}
				var rows, dropped = p15CompleteSigningRows(log)
				var expected = 1
				if scenario.fallback {
					expected = 2
				}
				if len(rows) != expected || dropped != 0 {
					t.Fatal("actual first-attempt/fallback observations differ")
				}
				for index, row := range rows {
					if !row.BodiesComplete || !bytes.Equal(row.RequestBody, payload) || row.DefaultTransport != (index == 0) {
						t.Fatal("actual request bytes or native transport identity differ")
					}
					if index == len(rows)-1 {
						if row.ErrorType != "" || row.ResponseStatus != scenario.status || !bytes.Equal(row.ResponseBody, body) || !row.ResponseURLMatchesTarget {
							t.Fatal("actual response observation differs")
						}
					} else if row.ErrorType == "" || row.ResponseStatus != 0 || len(row.ResponseBody) != 0 {
						t.Fatal("original first network failure was not retained")
					}
				}
				// Mutating a copied observation cannot retarget the original
				// request or change the bytes returned to the production caller.
				log.mu.Lock()
				log.rows[len(log.rows)-1].RequestBody[0] ^= 1
				log.rows[len(log.rows)-1].ResponseBody[0] ^= 1
				log.mu.Unlock()
				if !bytes.Equal(payload, []byte("P15_PUBLIC_OBSERVER_REQUEST_שלום")) || !bytes.Equal(body, baseline) {
					t.Fatal("observer shares production payload storage")
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if len(uploads) != 2 || !bytes.Equal(uploads[0], payload) || !bytes.Equal(uploads[1], payload) {
				t.Fatal("nil and enabled observers did not send identical complete actual requests")
			}
		})
	}
}

func TestP15SigningObservationCopyGuards(t *testing.T) {
	t.Run("private_target_not_recorded", func(t *testing.T) {
		var log = &signingPOSTObservationLog{targetURL: "https://public.example.invalid/sign"}
		log.record("https://different.example.invalid/sign", "text/plain", []byte("PUBLIC_CONTROL"), nil, nil, nil, true, time.Now().UTC())
		var rows, dropped = p15CompleteSigningRows(log)
		if len(rows) != 0 || dropped != 1 {
			t.Fatal("a nonselected request was retained")
		}
	})
	t.Run("independent_copies_and_two_attempt_bound", func(t *testing.T) {
		var target = "https://public.example.invalid/sign"
		var log = &signingPOSTObservationLog{targetURL: target}
		var request, response = []byte("PUBLIC_REQUEST"), []byte("PUBLIC_RESPONSE")
		log.record(target, "text/plain", request, nil, response, nil, true, time.Now().UTC())
		request[0], response[0] = 'X', 'Y'
		var rows, dropped = p15CompleteSigningRows(log)
		if dropped != 0 || len(rows) != 1 || string(rows[0].RequestBody) != "PUBLIC_REQUEST" || string(rows[0].ResponseBody) != "PUBLIC_RESPONSE" {
			t.Fatal("original observation aliases caller buffers")
		}
		log.record(target, "text/plain", request, nil, response, nil, false, time.Now().UTC())
		log.record(target, "text/plain", request, nil, response, nil, false, time.Now().UTC())
		rows, dropped = p15CompleteSigningRows(log)
		if len(rows) != 2 || dropped != 1 {
			t.Fatal("extra provider attempts were silently admitted")
		}
	})
	t.Run("oversized_observation_is_incomplete", func(t *testing.T) {
		var target = "https://public.example.invalid/sign"
		var log = &signingPOSTObservationLog{targetURL: target}
		var request = bytes.Repeat([]byte{'P'}, signingObservationMaxRequest+1)
		log.record(target, "text/plain", request, nil, []byte("PUBLIC_RESPONSE"), nil, true, time.Now().UTC())
		var rows, dropped = p15CompleteSigningRows(log)
		if dropped != 0 || len(rows) != 1 || rows[0].BodiesComplete || len(rows[0].RequestBody) != 0 || len(rows[0].ResponseBody) != 0 || rows[0].RequestBytes != len(request) {
			t.Fatal("bounded observation concealed missing original bytes")
		}
	})
}

func TestP15NativeCompleteSigningUploadGuards(t *testing.T) {
	for _, mode := range []string{"v2", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			var a, b, _, _, _ = p15BRG26StaleState(t, mode)
			for _, protocol := range []string{"multipart", "json"} {
				t.Run(protocol, func(t *testing.T) {
					var raw []byte
					var contentType = "application/json"
					if protocol == "multipart" {
						var buffer bytes.Buffer
						var writer = multipart.NewWriter(&buffer)
						var part, err = writer.CreateFormFile("file", p15BRG26Name+".shortcut")
						if err != nil {
							t.Fatal(err)
						}
						if _, err := part.Write(b); err != nil {
							t.Fatal(err)
						}
						if err := writer.Close(); err != nil {
							t.Fatal(err)
						}
						raw, contentType = buffer.Bytes(), writer.FormDataContentType()
					} else {
						var err error
						raw, err = json.Marshal(map[string]string{"shortcutName": p15BRG26Name, "shortcut": string(b)})
						if err != nil {
							t.Fatal(err)
						}
					}
					var upload, err = p15CompleteSigningUpload(protocol, contentType, raw)
					if err != nil || p15CompleteSigningUploadError(upload, protocol, b) != nil {
						t.Fatal("exact original compiled B upload was rejected", err)
					}
					var wrongName = upload
					wrongName.Name = "BRG26_STALE_A_NAME"
					if p15CompleteSigningUploadError(wrongName, protocol, b) == nil || p15CompleteSigningUploadError(upload, protocol, a) == nil {
						t.Fatal("stale A name or graph masqueraded as explicit B")
					}
					var changed = upload
					changed.Bytes = bytes.Clone(upload.Bytes)
					changed.Bytes[len(changed.Bytes)-1] ^= 1
					if p15CompleteSigningUploadError(changed, protocol, b) == nil {
						t.Fatal("mutated unsigned bytes were accepted")
					}
					if _, err := p15CompleteSigningUpload(protocol, contentType, append(bytes.Clone(raw), []byte("TRAILING_PUBLIC_CONTROL")...)); err == nil {
						t.Fatal("trailing request bytes were ignored")
					}
					if !bytes.Equal(upload.Bytes, b) {
						t.Fatal("negative controls mutated original unsigned B")
					}
				})
			}
		})
	}
}
