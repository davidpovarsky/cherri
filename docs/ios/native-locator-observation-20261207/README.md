# Bounded native locator failure observation

The original E03 UI case failed on source 15520f5a7121c5681f36e0fcfdd479fe8e29314b: definition content was absent after the original five-second assertion. Its complete 15-event, 7,715-byte trace records a current native selection ticket and rejects admission at the final locator identity check. The specific UIKit hierarchy cause is not yet observed.

This DEBUG-only change records a second bounded hierarchy observation after the existing guard rejects. It records runtime view classes and identities, ancestor depth, visited count, candidate count, window and visibility state. It does not record source, labels, user text, or credentials. The original twelve-ancestor / 512-view bounds remain, candidate details are capped at four, and the existing 512-record / 131,072-byte trace bounds remain unchanged.

The observation does not supply an editor, authorization, selection, retry, or completion to the product. All original production guards, the exact original locator body, and every test assertion and timeout are unchanged. Reverse-source proof and independent review were completed before native execution.

Source review: 68100185d78a725ed07463cfd50f1828f5c7d30a8cee5d8a2e72c27f5559bec6.
Original UI09 custody: 8d45c0aad482a7d5cf8f7e3355da1583a25e958d38fba118a8e7a97ab8e55b56.

One incremental build and the original E03 case will diagnose this remaining failure. This source-only commit does not claim UI acceptance. The accepted Enum, collection and earlier unit cases are not selected for replay.
