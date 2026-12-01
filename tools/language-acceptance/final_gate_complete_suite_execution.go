package main

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
)

func completeNativeCohortNativeIdentity(selected completeNativeCohortSelection) (map[string]any, error) {
	var identity map[string]any
	for _, key := range completeNativeSortedCaseKeys(selected.Cases) {
		row := selected.Cases[key]
		custody := row.Owner.Invocation.Custody
		candidate := map[string]any{"runId": custody.RunID, "hostId": custody.HostID,
			"controllerCommitSha": custody.SourceCommitSHA,
			"ownerSourceSHA256":   custody.Inputs["ownerSource"].SHA256}
		if custody.Kind != selected.Kind || row.Materials.RunNonce != custody.RunNonce ||
			!finalProvenanceHex(row.Materials.RunNonce, 32) || row.Materials.RunNonce == strings.Repeat("0", 32) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_CASE_SELECTION_NONCE_KIND")
		}
		if identity == nil {
			identity = candidate
		} else if !completeNativeJSONEqual(candidate, identity) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_ONE_NATIVE_IDENTITY")
		}
	}
	if identity == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_EMPTY_COHORT")
	}
	return identity, nil
}

func completeNativeCaseLibraryBindings(imports *completeNativeImportObservation) map[string]any {
	out := map[string]any{}
	for role, row := range imports.Workflows {
		out[role] = map[string]any{"context": row.ContextOriginal, "beforeImport": row.BeforeOriginal,
			"afterImport": row.AfterOriginal, "importDispatch": row.DispatchOriginal,
			"importReceipt": row.RecordOriginal, "closing": row.ClosingOriginal}
	}
	return out
}
func completeNativeSuiteCaseBinding(archive *completeNativeArchive, selected completeNativeSuiteCaseSelection,
	owner *completeNativeCaseObservation, runtime *completeNativeRuntimeObservation,
	inputs *completeNativeCaseInputs, imports *completeNativeImportObservation) (map[string]any, completeNativeCaseReceipt, error) {
	var empty completeNativeCaseReceipt
	original, err := archive.object(selected.Observation)
	if err != nil {
		return nil, empty, err
	}
	wanted := map[string]any{"schema": "cherri-native-complete-case-observation/1", "case": inputs.Case,
		"context": runtime.Context, "dispatch": runtime.Dispatch, "raw": runtime.Raw,
		"ownerOriginals": owner.Export["ownerOriginals"]}
	if owner.Kind == "dedicated53" {
		wanted["schema"] = "cherri-dedicated53-case-observation/1"
		wanted["registry"] = runtime.Registry
		wanted["workflowOriginals"] = owner.Export["workflowOriginals"]
	}
	if !completeNativeJSONEqual(original, wanted) {
		return nil, empty, fmt.Errorf("COMPLETE_NATIVE_SUITE_ASSEMBLED_CASE_ORIGINAL")
	}
	bindings := map[string]any{"observation": selected.Observation, "context": runtime.Context,
		"dispatch": runtime.Dispatch, "raw": runtime.Raw, "ownerOriginals": owner.Export["ownerOriginals"],
		"libraryRows": owner.Export["libraryRows"]}
	workflows := map[string]any(nil)
	if owner.Kind == "dedicated53" {
		workflows = finalProvenanceObject(owner.Export, "workflowOriginals")
		bindings["registry"] = runtime.Registry
		bindings["workflowOriginals"] = workflows
	}
	receipt := completeNativeCaseReceipt{
		Key: finalProvenanceString(inputs.Case, "key"), Requirement: finalProvenanceString(inputs.Case, "requirement"),
		CaseID: finalProvenanceString(inputs.Case, "caseId"), VariantID: finalProvenanceString(inputs.Case, "variantId"),
		Dialect: finalProvenanceString(inputs.Case, "dialect"), BuildProfile: finalProvenanceString(inputs.Case, "buildProfile"),
		Observation: selected.Observation, Packet: inputs.Packet, SourceReceipt: inputs.SourceReceipt,
		Context: runtime.Context, Dispatch: runtime.Dispatch, Raw: runtime.Raw,
		OwnerOriginals:    finalProvenanceObject(owner.Export, "ownerOriginals"),
		WorkflowOriginals: workflows, Registry: runtime.Registry,
		LibraryBindings: completeNativeCaseLibraryBindings(imports),
	}
	return bindings, receipt, nil
}
func completeNativeSuiteLibraryReplay(value any, selections map[string]any) error {
	cases, okay := value.(map[string]any)
	if !okay || len(cases) != len(selections) {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_LIBRARY_CASES")
	}
	for key, selection := range selections {
		roles, okay := selection.(map[string]any)
		actual, actualOkay := cases[key].(map[string]any)
		if !okay || !actualOkay || len(roles) != len(actual) {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_LIBRARY_ROLES")
		}
		for role, originals := range roles {
			row, okay := actual[role].(map[string]any)
			if !okay || !completeNativeKeys(row, "originals", "rowsSHA256") ||
				!completeNativeJSONEqual(row["originals"], originals) ||
				!finalProvenanceHex(finalProvenanceString(row, "rowsSHA256"), 64) {
				return fmt.Errorf("COMPLETE_NATIVE_SUITE_LIBRARY_ORIGINAL_SELECTION")
			}
		}
	}
	return nil
}

func completeNativeMaterialInputs(value any, key string, selected completeNativeMaterialSelection,
	source map[string]any, sourceReceipt completeNativeOriginal, token string) (*completeNativeCaseInputs, error) {
	object, okay := value.(map[string]any)
	if !okay || !completeNativeKeys(object, "Source", "SourceReceipt", "Case", "PacketToken", "Packet",
		"CanonicalExport", "CanonicalUnsigned", "CanonicalSource", "Workflows", "RootRole", "LiveSigning",
		"InputMode", "Input", "ExpectedDisplays", "MenuChoices", "RequiredRawKeys") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_MATERIAL_FIELDS")
	}
	inputs := new(completeNativeCaseInputs)
	if err := completeNativeConvert(value, inputs); err != nil {
		return nil, err
	}
	if finalProvenanceString(inputs.Case, "key") != key || !completeNativeJSONEqual(inputs.Source, source) ||
		inputs.SourceReceipt != sourceReceipt || inputs.PacketToken != token ||
		inputs.Packet != selected.Packet || !reflect.DeepEqual(inputs.CanonicalExport, selected.CanonicalExport) ||
		!reflect.DeepEqual(inputs.CanonicalUnsigned, selected.CanonicalUnsigned) ||
		!reflect.DeepEqual(inputs.CanonicalSource, selected.CanonicalSource) ||
		!reflect.DeepEqual(inputs.Input, selected.Input) || len(inputs.Workflows) != len(selected.Workflows) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_MATERIAL_SOURCE_AND_ORIGINALS")
	}
	for role, workflow := range inputs.Workflows {
		original, present := selected.Workflows[role]
		if !present || workflow.Unsigned != original.Unsigned ||
			!reflect.DeepEqual(workflow.OriginalSigned, original.OriginalSigned) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_MATERIAL_WORKFLOW_PINS")
		}
	}
	return inputs, nil
}

func completeNativeValidateCohort(ctx context.Context, in *finalProvenanceInputs,
	source *completeNativeSourceAuthority, controllers map[string]*completeNativeSourceAuthority,
	expected *completeNativeSuiteExpected, selectionID, kind, directory string,
	controllerUsage map[string]bool, closingChecks *[]completeNativeCohortClosingCheck) (*completeNativeCohortObservation, error) {
	if closingChecks == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_CLOSING_CONTEXT")
	}
	raw, err := completeNativeExternalOriginal(in, selectionID, completeNativeSuiteReceiptLimit)
	if err != nil {
		return nil, err
	}
	var selected completeNativeCohortSelection
	if err := completeNativeStrictDecode(raw, &selected); err != nil {
		return nil, err
	}
	requirements, count := completeNativeExpectedRequirements(kind)
	if selected.Schema != "cherri-complete-native-cohort-selection/1" || selected.Kind != kind ||
		selected.ExecutionProtocol != completeNativeCohortProtocol(kind) || len(selected.Cases) != count ||
		count == 0 || !finalProvenanceHex(selected.PacketToken, 32) || selected.PacketToken == strings.Repeat("0", 32) ||
		len(selected.Acquisitions) == 0 || len(selected.Acquisitions) > 10 ||
		selected.Signer.Path != "/usr/bin/shortcuts" || selected.Xcrun.Path != "/usr/bin/xcrun" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_COHORT_CONTEXT")
	}
	if (kind == "case" && (len(selected.Canonical) != 7 || selected.LiveSigning == nil)) ||
		(kind == "dedicated53" && (len(selected.Canonical) != 0 || selected.LiveSigning != nil ||
			selected.Packet.Command.CommandSeconds != 180)) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_EXACT_PRODUCERS")
	}
	archivePin, err := completeNativeExternalPin(in, selected.ArchiveFileID)
	if err != nil {
		return nil, err
	}
	bundle, err := completeNativeReadArchive(ctx, archivePin.Path,
		finalProvenanceFile{Bytes: archivePin.Bytes, SHA256: archivePin.SHA256}, selected.Members)
	if err != nil {
		return nil, err
	}
	sourceContext, err := completeNativeGoSourceContext(bundle, source, selected.SourceReceipt)
	if err != nil {
		return nil, err
	}
	manifest, err := bundle.object(selected.BundleManifest)
	if err != nil {
		return nil, err
	}
	nativeIdentity, err := completeNativeCohortNativeIdentity(selected)
	if err != nil {
		return nil, err
	}
	manifestAcquisition := map[string]any{"kind": "mac-owned-native-custody/1", "nativeIdentity": nativeIdentity}
	if !completeNativeJSONEqual(manifest["source"], sourceContext) ||
		!completeNativeJSONEqual(manifest["acquisition"], manifestAcquisition) ||
		finalProvenanceString(manifest, "executionProtocol") != selected.ExecutionProtocol ||
		len(finalProvenanceObject(manifest, "cases")) != count {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_MANIFEST_EXTERNAL_JOIN")
	}
	out := &completeNativeCohortObservation{Schema: completeNativeCohortSchema, Kind: kind, Source: sourceContext,
		CaseCount: count, Requirements: append([]string{}, requirements...), Cases: map[string]completeNativeCaseReceipt{},
		Originals: map[string]completeNativeOriginal{"archive": archivePin, "manifest": selected.BundleManifest,
			"sourceReceipt": selected.SourceReceipt, "buildResult": selected.Build.Result},
		NativeIdentity: nativeIdentity, BridgeInvocations: map[string]map[string]completeNativeOriginal{}}
	for name, id := range map[string]string{"selection": selectionID, "sourceInventory": expected.SourceInventoryID,
		"sourceTree": expected.SourceTreeID} {
		pin, err := completeNativeExternalPin(in, id)
		if err != nil {
			return nil, err
		}
		out.Originals[name] = pin
	}
	build, err := completeNativeAuthenticateBuild(ctx, bundle, source, selected.Build)
	if err != nil {
		return nil, err
	}
	if selected.Build.Invocation.Custody.HostID != finalProvenanceString(nativeIdentity, "hostId") ||
		selected.Build.Invocation.Custody.SourceCommitSHA != source.Source.SHA {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_BUILD_HOST_SOURCE")
	}
	acquisitions := map[string]*completeNativeGoAcquisitionObservation{}
	for _, name := range completeNativeSortedCaseKeys(selected.Acquisitions) {
		row := selected.Acquisitions[name]
		controller, present := controllers[row.Controller]
		if name == "" || !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_CONTROLLER_SELECTION")
		}
		observed, err := completeNativeAuthenticateGoAcquisition(ctx, in, bundle, controller, source, row.Selection)
		if err != nil {
			return nil, err
		}
		acquisitions[name] = observed
		controllerUsage[row.Controller] = true
		for id, pin := range observed.ProviderOriginals {
			external, err := completeNativeExternalPin(in, id)
			if err != nil {
				return nil, err
			}
			if external.Bytes != pin.Bytes || external.SHA256 != pin.SHA256 {
				return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_PROVIDER_ORIGINAL_JOIN")
			}
			out.Originals["provider:"+name+":"+id] = external
		}
		controllerSelection := expected.ControllerSources[row.Controller]
		for field, id := range map[string]string{"commit": controllerSelection.CommitOriginalID,
			"inventory": controllerSelection.InventoryID, "tree": controllerSelection.TreeID} {
			pin, err := completeNativeExternalPin(in, id)
			if err != nil {
				return nil, err
			}
			out.Originals["controller:"+row.Controller+":"+field] = pin
		}
	}
	used := map[string]bool{}
	producer := func(name string, selection completeNativeGoProducerSelection, record any) (*completeNativeGoProducerObservation, error) {
		acquired, present := acquisitions[selection.Acquisition]
		if !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_PRODUCER_ACQUISITION")
		}
		observed, err := completeNativeAuthenticateGoProducer(ctx, bundle, source, acquired, selection)
		if err != nil {
			return nil, err
		}
		if !completeNativeJSONEqual(record, observed.Record) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_ORIGINAL_PRODUCER_RECORD")
		}
		used[selection.Acquisition] = true
		for channel, pin := range selection.Command.Originals {
			out.Originals["producer:"+name+":"+channel] = pin
		}
		return observed, nil
	}
	canonical := map[string]any{}
	originals := finalProvenanceObject(manifest, "canonicalGoExports")
	if kind == "case" && len(originals) != 7 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_SEVEN_CANONICAL_RECORDS")
	}
	for _, name := range completeNativeSortedCaseKeys(selected.Canonical) {
		record, present := originals[name]
		if !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_CANONICAL_GROUP")
		}
		observed, err := producer(name, selected.Canonical[name], record)
		if err != nil {
			return nil, err
		}
		canonical[name] = observed.Binding
	}
	packet, err := producer("packet", selected.Packet, manifest["packetGoExport"])
	if err != nil {
		return nil, err
	}
	bindings := map[string]any{"packet": packet.Binding}
	var live map[string]any
	if kind == "case" {
		bindings["canonical"] = canonical
		actual, err := producer("liveSigning", selected.LiveSigning.Producer, manifest["liveSigningGoExport"])
		if err != nil {
			return nil, err
		}
		live, err = completeNativeAuthenticateLiveSigning(ctx, bundle, actual, *selected.LiveSigning)
		if err != nil {
			return nil, err
		}
	}
	if len(used) != len(acquisitions) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_UNUSED_ACQUISITION")
	}
	session, err := completeNativePrepareBridge(ctx, bundle, source, selected.Bridge, directory)
	if err != nil {
		return nil, err
	}
	request := func() map[string]any {
		return map[string]any{"schema": "cherri-native-complete-intake-bridge-request/1", "kind": kind,
			"bundleRoot": session.BundleRoot, "sourceRoot": session.SourceRoot, "members": bundle.Members,
			"bundleManifest": selected.BundleManifest, "source": sourceContext, "sourceReceipt": selected.SourceReceipt}
	}
	caseOriginals := map[string]any{}
	for key, row := range selected.Cases {
		if !completeNativeJSONEqual(finalProvenanceObject(manifest, "cases")[key], row.Observation) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_CASE_OBSERVATION_SELECTION")
		}
		caseOriginals[key] = row.Materials
	}
	materialRequest := request()
	materialRequest["executionProtocol"] = selected.ExecutionProtocol
	materialRequest["packetToken"] = selected.PacketToken
	materialRequest["producerBindings"] = bindings
	materialRequest["liveSigning"] = live
	materialRequest["caseOriginals"] = caseOriginals
	materials, err := session.invoke(ctx, "materials", materialRequest)
	if err != nil {
		return nil, err
	}
	out.MaterialsOriginal = materials.OutputOriginal
	out.BridgeInvocations["materials"] = materials.Originals
	materialCases := finalProvenanceObject(materials.Output, "cases")
	if len(materialCases) != count {
		return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_DERIVED_CASE_INVENTORY")
	}
	caseBindings := map[string]any{}
	libraryBindings := map[string]any{}
	custodyCases := map[string]any{}
	nonces := map[string]bool{}
	jobs := map[string]bool{}
	for _, key := range completeNativeSortedCaseKeys(selected.Cases) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		selection := selected.Cases[key]
		value, present := materialCases[key]
		if !present {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_MISSING_DERIVED_CASE")
		}
		inputs, err := completeNativeMaterialInputs(value, key, selection.Materials, sourceContext,
			selected.SourceReceipt, selected.PacketToken)
		if err != nil {
			return nil, err
		}
		owner, err := completeNativeAuthenticateCaseOwner(ctx, bundle, source, build, selection.Owner, inputs.Case)
		if err != nil {
			return nil, err
		}
		custody := selection.Owner.Invocation.Custody
		if custody.SourceCommitSHA != source.Source.SHA || owner.Kind != kind ||
			finalProvenanceString(owner.Plan, "runNonce") != selection.Materials.RunNonce ||
			finalProvenanceString(owner.Plan, "runId") != finalProvenanceString(nativeIdentity, "runId") ||
			nonces[custody.RunNonce] || jobs[custody.JobID] {
			return nil, fmt.Errorf("COMPLETE_NATIVE_SUITE_FRESH_NATIVE_OWNER")
		}
		nonces[custody.RunNonce] = true
		jobs[custody.JobID] = true
		test, err := completeNativeCaseXCTest(bundle, owner, build)
		if err != nil {
			return nil, err
		}
		processes, err := completeNativeCaseProcesses(ctx, bundle, owner, build, test, inputs.LiveSigning)
		if err != nil {
			return nil, err
		}
		device, err := completeNativeCaseDevice(bundle, owner, processes)
		if err != nil {
			return nil, err
		}
		if err := completeNativeCaseInstalledImage(bundle, owner, build, processes); err != nil {
			return nil, err
		}
		signing, err := completeNativeCaseSigning(ctx, bundle, owner, processes, inputs, selected.Signer)
		if err != nil {
			return nil, err
		}
		imports, err := completeNativeCaseImports(ctx, bundle, owner, processes, test, signing, selected.Xcrun)
		if err != nil {
			return nil, err
		}
		runtime, err := completeNativeCaseRuntime(ctx, bundle, owner, device, test, processes, signing, imports)
		if err != nil {
			return nil, err
		}
		binding, receipt, err := completeNativeSuiteCaseBinding(bundle, selection, owner, runtime, inputs, imports)
		if err != nil {
			return nil, err
		}
		caseBindings[key] = binding
		libraryBindings[key] = receipt.LibraryBindings
		out.Cases[key] = receipt
		// This receipt derives only from independently selected, fully authenticated
		// provider/launcher/owner originals. It does not manufacture a provider run.
		custodyCases[key] = map[string]any{"jobId": custody.JobID, "request": custody.RequestOriginal,
			"terminal": custody.TerminalOriginal, "invocation": custody.InvocationResult,
			"result": selection.Owner.Result, "observation": selection.Observation}
	}
	custody := map[string]any{"schema": "cherri-complete-native-authenticated-custody/1",
		"source": sourceContext, "kind": kind, "nativeIdentity": nativeIdentity,
		"archive": archivePin, "members": bundle.Members, "manifest": selected.BundleManifest,
		"build": map[string]any{"request": selected.Build.Invocation.Custody.RequestOriginal,
			"terminal":   selected.Build.Invocation.Custody.TerminalOriginal,
			"invocation": selected.Build.Invocation.Custody.InvocationResult, "result": selected.Build.Result},
		"cases": custodyCases, "providerAuthenticationExecuted": true, "nativeExecutionPerformedByIntake": false}
	out.CustodyReceipt, err = completeNativeWriteDerived(session.Root, "custody.derived.json", custody)
	if err != nil {
		return nil, err
	}
	acquisition := map[string]any{"kind": "mac-owned-native-custody/1", "nativeIdentity": nativeIdentity,
		"members": bundle.Members, "custody": map[string]any{"archiveBytes": archivePin.Bytes,
			"archiveSHA256": archivePin.SHA256, "custodyReceiptSHA256": out.CustodyReceipt.SHA256}}
	replayExpected := map[string]any{"source": sourceContext, "executionProtocol": selected.ExecutionProtocol,
		"acquisition": acquisition, "bundleManifestPath": selected.BundleManifest.Path,
		"caseBindings": caseBindings, "packetToken": selected.PacketToken}
	if kind == "case" {
		replayExpected["producerBindings"] = bindings
		replayExpected["liveSigning"] = live
	} else {
		replayExpected["packetProducerBinding"] = packet.Binding
	}
	replayRequest := request()
	replayRequest["expected"] = replayExpected
	replayRequest["libraryBindings"] = libraryBindings
	replay, err := session.invoke(ctx, "replay", replayRequest)
	if err != nil {
		return nil, err
	}
	out.ReplayOriginal = replay.OutputOriginal
	out.BridgeInvocations["replay"] = replay.Originals
	if err := completeNativeSuiteLibraryReplay(replay.Output["libraryBindings"], libraryBindings); err != nil {
		return nil, err
	}
	out.ReplayResult = finalProvenanceObject(replay.Output, "result")
	if err := completeNativeAttachSemantics(out, true); err != nil {
		return nil, err
	}
	if err := completeNativeCohortShape(out, kind, source.Source); err != nil {
		return nil, err
	}
	closing := completeNativeCohortClosingCheck(func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := session.recheck(ctx); err != nil {
			return err
		}
		if _, err := completeNativeExternalOriginal(in, selectionID, completeNativeSuiteReceiptLimit); err != nil {
			return err
		}
		for _, name := range completeNativeSortedCaseKeys(acquisitions) {
			acquired := acquisitions[name]
			if err := acquired.Artifact.recheck(ctx); err != nil {
				return err
			}
			for _, id := range completeNativeSortedCaseKeys(acquired.ProviderOriginals) {
				if _, err := completeNativeExternalOriginal(in, id, completeNativeSuiteReceiptLimit); err != nil {
					return err
				}
			}
		}
		if err := bundle.recheck(ctx); err != nil {
			return err
		}
		return completeNativeRecheckCohortDerived(ctx, out)
	})
	if err := closing(ctx); err != nil {
		return nil, err
	}
	*closingChecks = append(*closingChecks, closing)
	return out, ctx.Err()
}

func completeNativeValidateSuite(ctx context.Context, in *finalProvenanceInputs,
	selected *completeNativeSuiteExpected, directory string) (completeNativeSuiteObservation, error) {
	out := completeNativeSuiteObservation{Schema: completeNativeSuiteSchema,
		CohortReceipts: map[string]completeNativeOriginal{}, FormalAcceptanceGranted: false}
	if selected == nil {
		return out, finalProvenancePending("COMPLETE_NATIVE_SUITE_CONTEXT_MISSING")
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if _, limited := ctx.Deadline(); !limited {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_EXISTING_DEADLINE_REQUIRED")
	}
	if selected.Schema != completeNativeSuiteExpectedSchema || selected.Complete149SelectionID == "" ||
		selected.Dedicated53SelectionID == "" || selected.Complete149SelectionID == selected.Dedicated53SelectionID ||
		len(selected.ControllerSources) == 0 || len(selected.ControllerSources) > 10 {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_EXPECTED_CONTEXT")
	}
	if err := completeNativeBridgeCanonicalDirectory(directory); err != nil {
		return out, err
	}
	info, err := os.Lstat(directory)
	if err != nil || info.Mode().Perm()&0077 != 0 {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_PRIVATE_OUTPUT_DIRECTORY")
	}
	source, err := completeNativeLoadSourceAuthority(ctx, in, "implementation", selected.SourceInventoryID, selected.SourceTreeID)
	if err != nil {
		return out, err
	}
	out.Source = source.Source
	controllers := map[string]*completeNativeSourceAuthority{}
	for _, name := range completeNativeSortedCaseKeys(selected.ControllerSources) {
		if name == "" {
			return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_CONTROLLER_NAME")
		}
		authority, err := completeNativeSuiteController(ctx, in, selected.ControllerSources[name])
		if err != nil {
			return out, err
		}
		controllers[name] = authority
	}
	usage := map[string]bool{}
	var closingChecks []completeNativeCohortClosingCheck
	for _, lane := range []struct{ kind, id string }{{"case", selected.Complete149SelectionID}, {"dedicated53", selected.Dedicated53SelectionID}} {
		cohort, err := completeNativeValidateCohort(ctx, in, source, controllers, selected, lane.id, lane.kind, directory, usage, &closingChecks)
		if err != nil {
			return out, err
		}
		receipt, err := completeNativeWriteDerived(directory, "cohort-"+lane.kind+".derived.json", cohort)
		if err != nil {
			return out, err
		}
		out.CohortReceipts[lane.kind] = receipt
		if lane.kind == "case" {
			out.Complete149 = cohort
		} else {
			out.Dedicated53 = cohort
		}
	}
	if len(usage) != len(controllers) {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_UNUSED_CONTROLLER")
	}
	// Both cohorts run the same built harness and compiler/source inventory.
	left, right := out.Complete149, out.Dedicated53
	if left.Originals["buildResult"].Bytes != right.Originals["buildResult"].Bytes ||
		left.Originals["buildResult"].SHA256 != right.Originals["buildResult"].SHA256 ||
		!completeNativeJSONEqual(left.Source, right.Source) {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_ONE_SOURCE_AND_BUILD")
	}
	nonces, imports := map[string]bool{}, map[string]bool{}
	for _, cohort := range []*completeNativeCohortObservation{left, right} {
		for _, row := range cohort.Cases {
			nonce := finalProvenanceString(row.Context, "runNonce")
			if nonce == "" || nonces[nonce] {
				return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_REUSED_CASE_NONCE")
			}
			nonces[nonce] = true
			ids := []string{finalProvenanceString(row.Context, "workflowUUID")}
			if cohort.Kind == "dedicated53" {
				ids = nil
				for _, entry := range row.Registry {
					object, okay := entry.(map[string]any)
					if !okay {
						return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_REGISTRY")
					}
					ids = append(ids, finalProvenanceString(object, "workflowUUID"))
				}
			}
			for _, id := range ids {
				key := strings.ToLower(id)
				if key == "" || imports[key] {
					return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_REUSED_IMPORTED_WORKFLOW")
				}
				imports[key] = true
			}
		}
	}
	// Re-authenticate all independently selected source authorities at closure.
	again, err := completeNativeLoadSourceAuthority(ctx, in, "implementation", selected.SourceInventoryID, selected.SourceTreeID)
	if err != nil || !reflect.DeepEqual(again, source) {
		return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_SOURCE_CHANGED")
	}
	for name, selection := range selected.ControllerSources {
		again, err := completeNativeSuiteController(ctx, in, selection)
		if err != nil || !reflect.DeepEqual(again, controllers[name]) {
			return out, fmt.Errorf("COMPLETE_NATIVE_SUITE_CONTROLLER_CHANGED")
		}
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	out.RequirementsVerified = append(append([]string{}, completeNative149Requirements...), completeNative53Requirements...)
	out.CasesVerified = 202
	out.RuntimeVerified = true
	if err := completeNativeHydrateSuiteObservation(&out); err != nil {
		out.RuntimeVerified = false
		return out, err
	}
	// Re-read both cohorts' complete original sets after the later cohort and
	// hydration have finished. No first-cohort closing window remains open.
	if err := completeNativeCloseSuiteOriginals(ctx, closingChecks); err != nil {
		out.RuntimeVerified = false
		return out, err
	}
	return out, nil
}
