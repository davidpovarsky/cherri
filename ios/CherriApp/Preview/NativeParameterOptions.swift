import Foundation

/// Presentation only: reuse one original catalog contract for one compiler-
/// mapped authored argument. The existing source edit path remains the authority
/// for every choice; this adapter never generates or translates wire values.
enum NativeParameterOptions {
    static func values(action: NativeShortcutAction, key: String, value: ShortcutPreviewValue,
                       entries: [CherriActionInfo], mapped: [NativeSourceExpressionIndex.Region],
                       sourceMap: CherriPreviewSourceMap?) -> [String] {
        guard case .string(let current) = value, let sourceMap else { return [] }
        let calls = sourceMap.entries.filter {
            $0.actionIndex == action.id && $0.actionIdentifier == action.identifier
        }
        guard calls.count == 1, let call = calls.first,
              call.callStart >= 0, call.callStart < call.callEnd else { return [] }
        let arguments = call.parameters.filter { $0.wireKey == key }
        guard arguments.count == 1, let argument = arguments.first,
              argument.argumentStart >= call.callStart, argument.argumentStart < argument.argumentEnd,
              argument.argumentEnd <= call.callEnd else { return [] }
        let regions = mapped.filter { region in
            guard case .argument(let range) = region.origin else { return false }
            return range == call.callStart..<call.callEnd
                && region.range == argument.argumentStart..<argument.argumentEnd
        }
        guard regions.count == 1, let region = regions.first else { return [] }
        let definitions = entries.filter {
            $0.shortcutIdentifier == action.identifier && $0.name == region.context
        }
        guard definitions.count == 1, let definition = definitions.first else { return [] }
        let parameters = (definition.parameters ?? []).filter { $0.key == key }
        guard parameters.count == 1, let parameter = parameters.first,
              parameter.type == "text", !parameter.compileTimeMetadata,
              parameter.enum?.isEmpty == false,
              let values = parameter.enumValues, !values.isEmpty,
              Set(values.map { Data($0.utf8) }).count == values.count,
              values.contains(where: { $0.utf8.elementsEqual(current.utf8) }) else { return [] }
        return values
    }
}
