package main

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func renderTriggerReference() string {
	var out strings.Builder
	out.WriteString("# Cherri native trigger reference\n\n")
	fmt.Fprintf(&out, "**Trigger Fingerprint:** %s\n\n", schema.NativeTriggerFingerprint())
	out.WriteString("Generated from the same registry and field codecs used by Legacy, V2 and the compiler capabilities protocol. Registry authoring support does not certify event availability or execution on every Apple platform.\n\n")
	out.WriteString("Legacy uses one `#trigger family {JSON arguments}` directive per line. V2 uses `trigger family(named: value)` in the shortcut header. Options below include typed authoring controls and native parameter names; invalid values are rejected by the shared compiler.\n\n")
	out.WriteString("`platform` defaults to `ios`; use `macos` for native Date parameters. On macOS, HH:MM is an explicit 2001-01-01 UTC reference time; a complete RFC3339 date expresses an instant and preserves native imported dates. Apple timezone/event interpretation must be considered when choosing an instant. iOS uses hour/minute components. `uuid` is optional and preserves an imported automation identity.\n\n")
	out.WriteString("Notification input supports the native `Associated Content` property: `NotificationInput['Associated Content']` in Legacy and `NotificationInput[\"Associated Content\"]` in V2. Native event inputs require an actual matching automation context. They are not supplied by ordinary manual shortcut execution.\n\n")
	for _, trigger := range schema.NativeTriggerCatalog() {
		fmt.Fprintf(&out, "## %s\n\nNative identifier: `%s`.\n\n", trigger.Family, trigger.Identifier)
		if trigger.InputName != "" {
			fmt.Fprintf(&out, "Event input: `%s` (`%s`).\n\n", trigger.InputName, trigger.InputContentItemClass)
		}
		if trigger.RequiresOnDeviceConfiguration {
			out.WriteString("Requires `configureOnDevice: true`. Select the local resource and authorize access in Apple Shortcuts. The compiler does not create transferable permissions or security-scoped bookmarks.\n\n")
		}
		out.WriteString("| Option | Scope | iOS key | macOS key | Choices |\n|---|---|---|---|---|\n")
		for _, parameter := range trigger.Parameters {
			fmt.Fprintf(&out, "| `%s` | %s | %s | %s | %s |\n", parameter.Name, parameter.Scope,
				parameter.NativeKeys["ios"], parameter.NativeKeys["macos"], strings.Join(parameter.Choices, ", "))
		}
		out.WriteByte('\n')
	}
	return out.String()
}
