"""Offline controls for pagination's macro result and explicit V2 main boundary."""
import copy
import types
import unittest

from verify_paginate import PREFIX, PaginateGraphModel, extract_paginate_graph
from verify_debug_export import Value
from verify_paginate_callback_lifecycle import CallbackGraphModel


def empty_result_graph():
    name = "__cherri_paginate_public_control_results"
    return [
        {"WFWorkflowActionIdentifier": PREFIX + "list",
         "WFWorkflowActionParameters": {
             "WFItems": [], "UUID": "original-list", "CustomOutputName": "original-list"}},
        {"WFWorkflowActionIdentifier": PREFIX + "setvariable",
         "WFWorkflowActionParameters": {
             "WFVariableName": name,
             "WFInput": {"WFSerializationType": "WFTextTokenAttachment",
                         "Value": {"Type": "ActionOutput", "OutputUUID": "original-list",
                                   "OutputName": "original-list"}}}},
        {"WFWorkflowActionIdentifier": PREFIX + "getvariable",
         "WFWorkflowActionParameters": {
             "UUID": "result-read", "CustomOutputName": "Paginated Items",
             "WFVariable": {"WFSerializationType": "WFTextTokenAttachment",
                            "Value": {"Type": "Variable", "VariableName": name}}}},
    ]


def nothing():
    return {"WFWorkflowActionIdentifier": PREFIX + "nothing"}


class PaginateBoundaryTests(unittest.TestCase):
    def test_v2_boundary_accepts_omitted_or_empty_parameters_without_mutation(self):
        for terminal in (nothing(), {**nothing(), "WFWorkflowActionParameters": {}}):
            with self.subTest(terminal=terminal):
                graph = empty_result_graph() + [terminal]
                original = copy.deepcopy(graph)
                body, boundary = extract_paginate_graph(graph, legacy=False)
                self.assertEqual(boundary, "V2_EXPLICIT_VOID_VERIFIED")
                self.assertEqual(body, original[:-1])
                self.assertEqual(graph, original)
                self.assertIs(body[0], graph[0])

    def test_legacy_graph_is_unchanged_and_has_no_void_boundary(self):
        graph = empty_result_graph()
        body, boundary = extract_paginate_graph(graph, legacy=True)
        self.assertIs(body, graph)
        self.assertEqual(boundary, "LEGACY_UNCHANGED")
        with self.assertRaises(AssertionError):
            extract_paginate_graph(graph + [nothing()], legacy=True)

    def test_missing_extra_interior_or_moved_nothing_is_rejected(self):
        body = empty_result_graph()
        graphs = {
            "missing": body,
            "extra": body + [nothing(), nothing()],
            "interior": body[:2] + [nothing()] + body[2:] + [nothing()],
            "moved": body[:2] + [nothing()] + body[2:],
            "empty": [],
            "only-boundary": [nothing()],
            "malformed-terminal": body + [None],
        }
        for name, graph in graphs.items():
            with self.subTest(name=name), self.assertRaises(AssertionError):
                extract_paginate_graph(graph, legacy=False)

    def test_parameterized_or_annotated_terminal_nothing_is_rejected(self):
        terminals = [
            {**nothing(), "WFWorkflowActionParameters": p}
            for p in ({"UUID": "unreviewed-producer"}, {"WFInput": "value"},
                      {"WFOutput": "value"}, None, [], "")
        ] + [
            {**nothing(), "UUID": "unreviewed-top-level"},
            {**nothing(), "unknown": True},
            {"WFWorkflowActionIdentifier": "foreign.nothing"},
        ]
        for terminal in terminals:
            with self.subTest(terminal=terminal), self.assertRaises(AssertionError):
                extract_paginate_graph(empty_result_graph() + [terminal], legacy=False)

    def test_unknown_macro_effects_remain_rejected(self):
        for identifier in (PREFIX + "nothing", PREFIX + "share", "foreign.getvariable"):
            graph = empty_result_graph()
            graph.insert(2, {"WFWorkflowActionIdentifier": identifier})
            with self.subTest(identifier=identifier), self.assertRaises(AssertionError):
                extract_paginate_graph(graph + [nothing()], legacy=False)

    def test_result_must_bind_the_actual_uncoerced_original_list(self):
        def wrong_initializer(g):
            g[0]["WFWorkflowActionIdentifier"] = PREFIX + "dictionary"
        def nonempty_initializer(g):
            g[0]["WFWorkflowActionParameters"]["WFItems"] = ["unreviewed"]
        def missing_producer(g):
            del g[0]["WFWorkflowActionParameters"]["UUID"]
        def wrong_store(g):
            g[1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"] = "other-list"
        def coerced_store(g):
            g[1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["Aggrandizements"] = [{"Type": "Text"}]
        def wrong_variable(g):
            g[-1]["WFWorkflowActionParameters"]["WFVariable"]["Value"]["VariableName"] = "__cherri_paginate_public_control_seen"
        def coerced_result(g):
            g[-1]["WFWorkflowActionParameters"]["WFVariable"]["Value"]["Aggrandizements"] = [{"Type": "Text"}]
        def wrong_result_action(g):
            g[-1]["WFWorkflowActionIdentifier"] = PREFIX + "gettext"
        def overwritten_initializer(g):
            g.insert(2, copy.deepcopy(g[1]))
        for mutate in (wrong_initializer, nonempty_initializer, missing_producer,
                       wrong_store, coerced_store, wrong_variable, coerced_result,
                       wrong_result_action, overwritten_initializer):
            for legacy in (False, True):
                graph = empty_result_graph()
                mutate(graph)
                if not legacy:
                    graph.append(nothing())
                with self.subTest(mutation=mutate.__name__, legacy=legacy), self.assertRaises(AssertionError):
                    extract_paginate_graph(graph, legacy=legacy)

    def test_zero_budget_keeps_list_result_and_separate_main_completion(self):
        for legacy in (False, True):
            graph = empty_result_graph() + ([] if legacy else [nothing()])
            body, boundary = extract_paginate_graph(graph, legacy=legacy)
            server = types.SimpleNamespace(requests=[])
            result = PaginateGraphModel(server).run(body)
            self.assertEqual(len(body), 3)
            self.assertEqual(len(graph), 3 if legacy else 4)
            self.assertEqual(result.kind, "List")
            self.assertEqual(result.data, [])
            self.assertEqual(server.requests, [])
            self.assertEqual(boundary, "LEGACY_UNCHANGED" if legacy else "V2_EXPLICIT_VOID_VERIFIED")


class PaginateHeaderWireTests(unittest.TestCase):
    def authored_model(self, *, number=False):
        model = PaginateGraphModel(types.SimpleNamespace(requests=[]))
        producer = {
            "WFWorkflowActionIdentifier": PREFIX + ("number" if number else "gettext"),
            "WFWorkflowActionParameters": {
                "UUID": "actual-authored-header",
                "CustomOutputName": "authorization",
                ("WFNumberActionNumber" if number else "WFTextActionText"):
                    ("1" if number else "Bearer PAGINATE_SYNTHETIC_ONLY"),
            },
        }
        model.run([producer])
        return model

    def native_headers(self, dynamic):
        text = lambda value: {"WFSerializationType": "WFTextTokenString", "Value": {"string": value}}
        value = ({"WFSerializationType": "WFTextTokenAttachment",
                  "Value": {"Type": "ActionOutput", "OutputUUID": "actual-authored-header",
                            "OutputName": "authorization"}}
                 if dynamic else text("Bearer PAGINATE_SYNTHETIC_ONLY"))
        return {"WFSerializationType": "WFDictionaryFieldValue", "Value": {
            "WFDictionaryFieldValueItems": [
                {"WFKey": text("Authorization"), "WFItemType": 0, "WFValue": value},
                {"WFKey": text("X-Cherri-Client"), "WFItemType": 0, "WFValue": text("Cherri-P15")},
            ]}}

    def test_actual_literal_and_direct_attachment_forms(self):
        for dynamic in (False, True):
            with self.subTest(dynamic=dynamic):
                model = self.authored_model()
                self.assertEqual(model.http_headers(self.native_headers(dynamic)),
                                 {"Authorization": "Bearer PAGINATE_SYNTHETIC_ONLY", "X-Cherri-Client": "Cherri-P15"})

    def test_direct_attachment_requires_the_exact_supported_prior_text(self):
        for fault in ("missing-producer", "wrong-kind", "missing-value", "coercion",
                      "missing-identity", "wrong-wrapper", "empty-name", "extra-field"):
            with self.subTest(fault=fault):
                model, headers = self.authored_model(), self.native_headers(True)
                field = headers["Value"]["WFDictionaryFieldValueItems"][0]["WFValue"]
                ref = field["Value"]
                if fault == "missing-producer":
                    ref["OutputUUID"] = "unknown-output"
                elif fault == "wrong-kind":
                    ref["Type"] = "Variable"
                elif fault == "missing-value":
                    del field["Value"]
                elif fault == "coercion":
                    ref["Aggrandizements"] = [{"Type": "WFCoercionVariableAggrandizement"}]
                elif fault == "missing-identity":
                    del ref["OutputUUID"]
                elif fault == "wrong-wrapper":
                    field["WFSerializationType"] = "WFUnknownSerialization"
                elif fault == "empty-name":
                    ref["OutputName"] = ""
                else:
                    field["unknown"] = True
                with self.assertRaises((AssertionError, KeyError, ValueError)):
                    model.http_headers(headers)

    def test_model_does_not_silently_convert_number_to_text(self):
        with self.assertRaises(ValueError):
            self.authored_model(number=True).http_headers(self.native_headers(True))



class PaginateEmptyHeaderWireTests(unittest.TestCase):
    def test_canonical_empty_headers_are_read_without_rewriting_originals(self):
        forms = {
            "native_omitted_items": {"WFSerializationType": "WFDictionaryFieldValue", "Value": {}},
            "explicit_empty_items": {"WFSerializationType": "WFDictionaryFieldValue",
                                     "Value": {"WFDictionaryFieldValueItems": []}},
        }
        for name, headers in forms.items():
            with self.subTest(form=name):
                original = copy.deepcopy(headers)
                server = types.SimpleNamespace(requests=[])
                self.assertEqual(PaginateGraphModel(server).http_headers(headers), {})
                self.assertEqual(headers, original)
                self.assertEqual(server.requests, [])

    def test_empty_header_admission_does_not_hide_malformed_native_shapes(self):
        empty = {"WFSerializationType": "WFDictionaryFieldValue", "Value": {}}
        malformed = {
            "missing_wrapper": {},
            "missing_value": {"WFSerializationType": "WFDictionaryFieldValue"},
            "wrong_wrapper": {**empty, "WFSerializationType": "WFTextTokenAttachment"},
            "extra_outer_field": {**empty, "unexpected": True},
            "extra_inner_field": {**empty, "Value": {"unexpected": True}},
            "null_value": {**empty, "Value": None},
            "list_value": {**empty, "Value": []},
            "text_value": {**empty, "Value": ""},
            "bool_value": {**empty, "Value": False},
            "null_items": {**empty, "Value": {"WFDictionaryFieldValueItems": None}},
            "dictionary_items": {**empty, "Value": {"WFDictionaryFieldValueItems": {}}},
            "extra_items_field": {**empty, "Value": {"WFDictionaryFieldValueItems": [],
                                                    "unexpected": True}},
            "nested_wrapper": {**empty, "Value": copy.deepcopy(empty)},
        }
        for name, headers in malformed.items():
            with self.subTest(fault=name), self.assertRaises(AssertionError):
                PaginateGraphModel(types.SimpleNamespace(requests=[])).http_headers(headers)


class PaginateRepeatScopeTests(unittest.TestCase):
    models = (PaginateGraphModel, CallbackGraphModel)

    @staticmethod
    def action(name, **parameters):
        return {"WFWorkflowActionIdentifier": PREFIX + name,
                "WFWorkflowActionParameters": parameters}

    @staticmethod
    def variable(name):
        return {"Type": "Variable", "VariableName": name}

    def read(self, name, uuid):
        return self.action("getvariable", WFVariable=self.variable(name), UUID=uuid)

    def loop(self, kind, group, body, *, count=1, items="items"):
        parameter = ({"WFRepeatCount": count} if kind == "repeat.count"
                     else {"WFInput": self.variable(items)})
        return [self.action(kind, WFControlFlowMode=0, GroupingIdentifier=group, **parameter),
                *body,
                self.action(kind, WFControlFlowMode=2, GroupingIdentifier=group)]

    def model(self, model_type):
        model = model_type(types.SimpleNamespace(requests=[]))
        outer = Value("Dictionary", {"scope": Value("Text", "OUTER")})
        inner = Value("Dictionary", {"scope": Value("Text", "INNER"), "false": Value("Bool", False)})
        model.variables.update(outer_items=Value("List", [outer]),
                               inner_items=Value("List", [inner]))
        return model, outer, inner

    def test_count_each_uses_inner_item_and_independent_indices(self):
        graph = self.loop("repeat.count", "outer", self.loop(
            "repeat.each", "inner", [
                self.read("Repeat Item 2", "selected"),
                self.read("Repeat Index", "outer-index"),
                self.read("Repeat Index 2", "inner-index"),
            ], items="inner_items"), count=2)
        original = copy.deepcopy(graph)
        for model_type in self.models:
            with self.subTest(model=model_type.__name__):
                model, _, inner = self.model(model_type)
                model.run(graph)
                self.assertIs(model.outputs["selected"], inner)
                self.assertIs(model.outputs["selected"].data["false"].data, False)
                self.assertEqual((model.outputs["outer-index"].kind,
                                  model.outputs["outer-index"].data), ("Number", 2))
                self.assertEqual((model.outputs["inner-index"].kind,
                                  model.outputs["inner-index"].data), ("Number", 1))
                self.assertEqual(model.repeat_depth, 0)
                self.assertFalse(any(name.startswith("Repeat ") for name in model.variables))
                self.assertEqual(graph, original)

    def test_each_each_preserves_outer_and_rejects_stale_item_identity(self):
        graph = self.loop("repeat.each", "outer", [
            *self.loop("repeat.each", "inner", [
                self.read("Repeat Item", "outer"),
                self.read("Repeat Item 2", "selected"),
            ], items="inner_items"),
            self.read("Repeat Item", "outer-after"),
        ], items="outer_items")
        stale = copy.deepcopy(graph)
        selected = next(action for action in stale
                        if action["WFWorkflowActionParameters"].get("UUID") == "selected")
        selected["WFWorkflowActionParameters"]["WFVariable"] = self.variable("Repeat Item")
        for model_type in self.models:
            with self.subTest(model=model_type.__name__):
                model, outer, inner = self.model(model_type)
                model.run(graph)
                self.assertIs(model.outputs["outer"], outer)
                self.assertIs(model.outputs["outer-after"], outer)
                self.assertIs(model.outputs["selected"], inner)
                wrong, wrong_outer, wrong_inner = self.model(model_type)
                wrong.run(stale)
                self.assertIs(wrong.outputs["selected"], wrong_outer)
                self.assertIsNot(wrong.outputs["selected"], wrong_inner)

    def test_each_count_each_counts_every_scope_and_count_has_no_item(self):
        graph = self.loop("repeat.each", "outer", self.loop(
            "repeat.count", "middle", self.loop("repeat.each", "inner", [
                self.read("Repeat Item", "outer"),
                self.read("Repeat Item 3", "selected"),
                self.read("Repeat Index", "outer-index"),
                self.read("Repeat Index 2", "middle-index"),
                self.read("Repeat Index 3", "inner-index"),
            ], items="inner_items"), count=2), items="outer_items")
        wrong = copy.deepcopy(graph)
        selected = next(action for action in wrong
                        if action["WFWorkflowActionParameters"].get("UUID") == "selected")
        selected["WFWorkflowActionParameters"]["WFVariable"] = self.variable("Repeat Item 2")
        for model_type in self.models:
            with self.subTest(model=model_type.__name__):
                model, outer, inner = self.model(model_type)
                model.run(graph)
                self.assertIs(model.outputs["outer"], outer)
                self.assertIs(model.outputs["selected"], inner)
                self.assertEqual([model.outputs[name].data for name in
                                  ("outer-index", "middle-index", "inner-index")], [1, 2, 1])
                bad, _, _ = self.model(model_type)
                with self.assertRaisesRegex(KeyError, "Repeat Item 2"):
                    bad.run(wrong)
                self.assertEqual(bad.repeat_depth, 0)
                self.assertFalse(any(name.startswith("Repeat ") for name in bad.variables))

    def test_count_each_bare_item_is_undefined(self):
        graph = self.loop("repeat.count", "outer", self.loop(
            "repeat.each", "inner", [self.read("Repeat Item", "wrong")],
            items="inner_items"), count=2)
        for model_type in self.models:
            with self.subTest(model=model_type.__name__):
                model, _, _ = self.model(model_type)
                with self.assertRaisesRegex(KeyError, "Repeat Item"):
                    model.run(graph)
                self.assertEqual(model.repeat_depth, 0)
                self.assertNotIn("wrong", model.outputs)
                self.assertFalse(any(name.startswith("Repeat ") for name in model.variables))

    def test_nested_scopes_restore_existing_values_on_success_and_exception(self):
        for model_type in self.models:
            for fail in (False, True):
                with self.subTest(model=model_type.__name__, fail=fail):
                    model, outer, inner = self.model(model_type)
                    model.variables.update({
                        "Repeat Item": Value("Text", "saved outer item"),
                        "Repeat Index": Value("Number", 91),
                        "Repeat Item 2": None,
                        "Repeat Index 2": Value("Number", 92),
                    })
                    before = dict(model.variables)
                    body = [self.read("Repeat Item 2", "selected")]
                    if fail:
                        body.append(self.read("missing-source-variable", "unreachable"))
                    graph = self.loop("repeat.each", "outer", self.loop(
                        "repeat.each", "inner", body, items="inner_items"), items="outer_items")
                    if fail:
                        with self.assertRaisesRegex(KeyError, "missing-source-variable"):
                            model.run(graph)
                    else:
                        model.run(graph)
                    self.assertIs(model.outputs["selected"], inner)
                    self.assertEqual(set(model.variables), set(before))
                    for key, value in before.items():
                        self.assertIs(model.variables[key], value)
                    self.assertEqual(model.repeat_depth, 0)
                    model.run(self.loop("repeat.each", "following",
                                        [self.read("Repeat Item", "following-item")],
                                        items="outer_items"))
                    self.assertIs(model.outputs["following-item"], outer)
                    for key, value in before.items():
                        self.assertIs(model.variables[key], value)

    def test_zero_iterations_preserve_previous_output_and_scope(self):
        for model_type in self.models:
            for kind in ("repeat.count", "repeat.each"):
                with self.subTest(model=model_type.__name__, kind=kind):
                    model, _, _ = self.model(model_type)
                    model.variables["empty"] = Value("List", [])
                    before = dict(model.variables)
                    graph = [self.action("gettext", WFTextActionText="before", UUID="before"),
                             *self.loop(kind, "empty", [self.read("undefined", "unreached")],
                                        count=0, items="empty")]
                    result = model.run(graph)
                    self.assertIs(result, model.outputs["before"])
                    self.assertEqual(result.data, "before")
                    self.assertNotIn("unreached", model.outputs)
                    self.assertEqual(set(model.variables), set(before))
                    for key, value in before.items():
                        self.assertIs(model.variables[key], value)
                    self.assertEqual(model.repeat_depth, 0)

if __name__ == "__main__":
    unittest.main()
