
    private func openCollectionControlFixture() throws -> (XCUIElement, XCUIElementQuery) {
        continueAfterFailure = false
        app = XCUIApplication()
        app.launchArguments = ["--uitesting", "-AppleLanguages", "(en)",
                               "-AppleKeyboards", "('en_US@hw=US;sw=QWERTY')",
                               "-Cherri.livePreview", "NO"]
        app.launch()
        let editor = try openFixture()
        expectCollectionDocument(editor, fixture)
        let build = try button("buildButton")
        XCTAssertTrue(wait { build.isEnabled })
        build.tap()
        XCTAssertTrue(wait(15) { self.app.staticTexts["compiledStatusText"].exists })
        try paneButton("preview").tap()
        let collections = app.buttons.matching(NSPredicate(
            format: "identifier BEGINSWITH %@", "nativeSourceCollection_"
        ))
        XCTAssertTrue(wait(10) { self.visible(collections) != nil },
                      "The original Dictionary card must expose its native source editor")
        try XCTUnwrap(visible(collections)).tap()
        XCTAssertFalse(try button("nativeSourceSave").isEnabled)
        return (editor, collections)
    }

    private func expectCollectionDocument(_ editor: XCUIElement, _ expected: String) {
        XCTAssertTrue(wait(12) {
            guard editor.exists, let value = editor.value as? String else { return false }
            return value.utf8.elementsEqual(expected.utf8)
        }, "The real document must retain the exact authored UTF-8 source")
    }

    private func expectCollectionDraft(_ expected: String) throws {
        let editors = app.textViews.matching(identifier: "nativeSourceExpression")
        if visible(editors) == nil {
            try button("Source Expression").tap()
        }
        XCTAssertTrue(wait { self.visible(editors) != nil },
                      "The production disclosure must expose the current draft")
        let editor = try XCTUnwrap(visible(editors))
        XCTAssertTrue(wait {
            guard let value = editor.value as? String else { return false }
            return value.utf8.elementsEqual(expected.utf8)
        }, "Collection operations must retain the exact current UTF-8 draft and trivia")
    }

    private func saveCollectionDraft() throws {
        let save = try button("nativeSourceSave")
        XCTAssertTrue(wait { save.isEnabled },
                      "Only a changed, valid current draft can be submitted")
        XCTAssertTrue(save.isHittable)
        save.tap()
    }

    private func removeCollectionItem(_ sourceValue: String) throws {
        let controls = app.buttons.matching(NSPredicate(
            format: "label == %@ AND value == %@", "Remove item", sourceValue
        ))
        XCTAssertTrue(wait { self.visible(controls) != nil },
                      "Exactly the requested original row must expose a Remove item control")
        let remove = try XCTUnwrap(visible(controls))
        XCTAssertTrue((remove.value as? String)?.utf8.elementsEqual(sourceValue.utf8) == true)
        XCTAssertTrue(remove.isEnabled)
        remove.tap()
    }

    private func replaceCollectionText(_ current: String, with replacement: String) throws {
        let inputs = app.descendants(matching: .any).matching(identifier: "nativeSourceScalarInput")
        XCTAssertTrue(wait { self.visible(inputs) != nil })
        let input = try XCTUnwrap(visible(inputs))
        XCTAssertTrue((input.value as? String)?.utf8.elementsEqual(current.utf8) == true)
        input.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.5)).tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        input.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: current.count) + replacement)
        XCTAssertTrue(wait {
            (input.value as? String)?.utf8.elementsEqual(replacement.utf8) == true
        }, "The native text field must contain the exact replacement before its Done action")
        try saveCollectionDraft()
    }

    private func attachCollectionState(_ name: String) {
        let hierarchy = XCTAttachment(string: app.debugDescription)
        hierarchy.name = name + " hierarchy"
        hierarchy.lifetime = .keepAlways
        add(hierarchy)
        let image = XCTAttachment(screenshot: app.screenshot())
        image.name = name + " screenshot"
        image.lifetime = .keepAlways
        add(image)
    }

    func testCollectionDraftAddRemoveRetainsUnicodeAndCancelLeavesSourceExact() throws {
        let (editor, collections) = try openCollectionControlFixture()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("Value: \"first\"").tap()
        try replaceCollectionText("first", with: "שלום🍒")
        XCTAssertTrue(wait { self.named(["Value: \"שלום🍒\""]) != nil })

        // The earlier scalar save changed the byte lengths in this live draft.
        // These are ordinary new UI taps, not an injected stale callback.
        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Value: \"\""]) != nil })
        try removeCollectionItem("\"second\"")
        try expectCollectionDraft("[\"שלום🍒\",  \"\"]")
        attachCollectionState("Current Unicode list after Add and Remove")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: [\"שלום🍒\",  \"\"]"]) != nil })
        try expectCollectionDraft("{\"age\": 25, \"values\": [\"שלום🍒\",  \"\"]}")
        attachCollectionState("Parent dictionary before document commit")
        try button("Cancel").tap()
        XCTAssertTrue(wait(8) { self.visible(collections) != nil },
                      "Cancel must dismiss the uncommitted parent draft")
        try paneButton("code").tap()
        expectCollectionDocument(editor, fixture)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists,
                      "Cancelling draft-only changes must preserve the original compilation")
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attachCollectionState("Exact original document after collection cancellation")
    }

    func testNestedDictionaryAndListAddRemovePublishAtomicallyWithUndoRedo() throws {
        let (editor, collections) = try openCollectionControlFixture()
        try button("Value: [\"first\", \"second\"]").tap()
        try button("nativeSourceAddItem").tap()
        try button("Value: \"\"").tap()
        try button("nativeSourceChangeType").tap()
        try button("Dictionary").tap()

        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Key: \"key\""]) != nil })
        try button("nativeSourceAddItem").tap()
        XCTAssertTrue(wait { self.named(["Key: \"key2\""]) != nil },
                      "A second Add must use the current dictionary keys")
        try removeCollectionItem("\"key\"")
        try expectCollectionDraft("{ \"key2\": \"\"}")
        attachCollectionState("Nested dictionary after two Adds and one Remove")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: { \"key2\": \"\"}"]) != nil })
        try removeCollectionItem("\"first\"")
        try expectCollectionDraft("[ \"second\", { \"key2\": \"\"}]")
        attachCollectionState("Parent list retaining the nested dictionary")
        try saveCollectionDraft()

        XCTAssertTrue(wait { self.named(["Value: [ \"second\", { \"key2\": \"\"}]"]) != nil })
        try expectCollectionDraft("{\"age\": 25, \"values\": [ \"second\", { \"key2\": \"\"}]}")
        try saveCollectionDraft()
        XCTAssertTrue(wait(15) { self.visible(collections) != nil },
                      "The complete parent edit must compile before the native sheet dismisses")
        try paneButton("code").tap()
        let changed = "let settings = {\"age\": 25, \"values\": [ \"second\", { \"key2\": \"\"}]}\nshow(settings[\"age\"])\n"
        expectCollectionDocument(editor, changed)
        XCTAssertTrue(app.staticTexts["compiledStatusText"].exists)
        attachCollectionState("Exact source after nested collection commit")

        try button("workspaceOptionsButton").tap()
        let undo = try button("undoSourceButton")
        XCTAssertTrue(undo.isEnabled)
        undo.tap()
        expectCollectionDocument(editor, fixture)
        XCTAssertTrue(wait { !self.app.staticTexts["compiledStatusText"].exists },
                      "One Undo must restore the whole parent transaction and invalidate its preview")
        attachCollectionState("One Undo restores the original nested collection source")

        try button("workspaceOptionsButton").tap()
        let redo = try button("redoSourceButton")
        XCTAssertTrue(redo.isEnabled)
        redo.tap()
        expectCollectionDocument(editor, changed)
        XCTAssertFalse(app.staticTexts["compiledStatusText"].exists)
        XCTAssertFalse(app.webViews.firstMatch.exists)
        attachCollectionState("One Redo restores the complete nested collection edit")
    }
