"""Publish the exact preconstructed source merge and preserved original components; no generator or test."""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import platform
import re
import stat
import sys
import time

P = Path(__file__).resolve().parent
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
SOURCE = "eaeb42426828df8f139e2f6e61814d06cc84b908"
SOURCE_TREE = "5a8aa1c44a5442049a75e84c7ae55c77c5316fc8"
TARGET = '4bde88d2db50731afc19fb07aa291e20607da740'
TARGET_TREE = '04a3fb6eb968d2a512913eef6b388ac3a4faa16a'
RAW_COMMIT_BYTES = 1204
RAW_COMMIT_SHA256 = 'beb484b6002a48dc61a3c732e5b43b890467883958f2f6e99c36cebcb2f34e60'
BUNDLE_BYTES = 255717
BUNDLE_SHA256 = '99265726322c5e5c9aaf82b383696883d20b537ae7fae6b44534b5ca7ca4729a'
BUNDLE_REF = "HEAD"
TARGET_REF = 'refs/heads/proof/cherri-p10r15-coherent-m4-original-20261201'
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-coherent-m4-original-object-publish-20261201'
REPOSITORY = "davidpovarsky/cherri"
REMOTE = "https://github.com/davidpovarsky/cherri.git"
WORKFLOW = '.github/workflows/p10r15-coherent-m4-original-object-publish.yml'
CONTROLLER_PATHS = (
    WORKFLOW,
    'tools/ci/coherent_m4_original_publish/publish.py',
    'tools/ci/coherent_m4_original_publish/owned_source_process.py',
    'tools/ci/coherent_m4_original_publish/coherent-M4.original.bundle',
)
PRODUCTS = {'.github/workflows/build-test.yml': {'blob': '6c9dc4931b54da7f9b33b126bc0787fa3d50601c',
                                      'bytes': 20763,
                                      'mode': '100644',
                                      'sha256': '8cb0c9c32f43594ddb63f5496353d4ce66310b5137b39ed65b5a1a6e119eba26'},
 '.github/workflows/openminis-skill.yml': {'blob': '27153cb90d63a5adc59ae842810ca3b4c74b6c09',
                                           'bytes': 18697,
                                           'mode': '100644',
                                           'sha256': 'b50d0b86b8227414f4be2ccb8bf45e0e665e26f359262ef7f4814389e90f3b5b'},
 'cache_blocks_legacy.go': {'blob': '74da9a1f83de6a2b6117f2e1912d6a038e5d9acf',
                            'bytes': 4745,
                            'mode': '100644',
                            'sha256': 'f531db7f4b2e8edf2046d69bc468f5c639196ce3bf20ef5f4dfe6fdd901c66cb'},
 'docs/ai-team/handoffs/cherri-p10r15-pro01-r2-20261201.md': {'blob': 'e24d81e8f2c16fc806b68997c2f5f74998219ed3',
                                                              'bytes': 15337,
                                                              'mode': '100644',
                                                              'sha256': '1acbd70017bb51a21f6aa21e14950143f48c603e808a48060ac408d7f1eb847e'},
 'docs/fork-action-provenance.json': {'blob': '2a522bfc5f81ba7838184638b65e22e785519dfa',
                                      'bytes': 324601,
                                      'mode': '100644',
                                      'sha256': '8bb8c219a516ef77da1f74b59c44d02ba556f2a6d370b5418797c57998f3d5ba'},
 'internal/shortcutcompare/compiled_scopes.go': {'blob': 'cc74e64ba75d788297debc30c33c1a3f53034131',
                                                 'bytes': 13934,
                                                 'mode': '100644',
                                                 'sha256': '765322e613ca2d9078becea4e5e43092e151a91e7df39ccb90fe92de976199cf'},
 'internal/shortcutcompare/compiled_scopes_test.go': {'blob': 'af6335d3df039bdee776dcc1395fdda140eb5bda',
                                                      'bytes': 21607,
                                                      'mode': '100644',
                                                      'sha256': '55fada3ba0200636c0d974258dc8d856319fcc59083760e18c59bfc3af2a23b9'},
 'internal/shortcutcompare/compiled_sources.go': {'blob': 'ee6b61621f77b1343d6a5bab6583e86f0ff55e52',
                                                  'bytes': 9238,
                                                  'mode': '100644',
                                                  'sha256': 'b37e9b6ba856d96363efea8aef4a00fe638754a4dbfb85b057e5358ba2aeb444'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/legacy.cherri': {'blob': '018f4bdad9e5493703fd71f0b0453dfe59a0e8ed',
                                                                           'bytes': 118,
                                                                           'mode': '100644',
                                                                           'sha256': '1c0e6d3a1e5fe64a9a7d41286dc5a162d128eb1d84bad778004c4172e704236e'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/legacy.json': {'blob': '8237d87d906ed09abaac0272bf5981ea58afa8bc',
                                                                         'bytes': 132089,
                                                                         'mode': '100644',
                                                                         'sha256': '216a8629bac0de0619bde625adfbdf0af6459c23f3738005167b6985c29d8910'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/provenance.json': {'blob': '32ca8afed9e5f33c9d0881a37382c532ca8a63df',
                                                                             'bytes': 1948,
                                                                             'mode': '100644',
                                                                             'sha256': '72c780007be55f5047f29937c62162c298f4fd1b1d39aef55c463fc5f0915aad'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes.cherri': {'blob': '012761d25741c3df2cba2967434d175ff956e928',
                                                                                                      'bytes': 178,
                                                                                                      'mode': '100644',
                                                                                                      'sha256': 'd3940a974c17c81c1dd49fbc458acb78d57b02b3a1e5d44f6d7b44a5f17d407c'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_legacy.shortcut': {'blob': 'e4892b10bfa454d80661af9be23d18a8b54d8051',
                                                                                                               'bytes': 1090939,
                                                                                                               'mode': '100644',
                                                                                                               'sha256': 'e2d5df3525aaaf7471c0f3af9f993411950a9050d84a38c117cd9ad5ca697dc1'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_v2.cherri': {'blob': '21cb520a9c9392f1d3a2dac33d922b5084b3a94f',
                                                                                                         'bytes': 213,
                                                                                                         'mode': '100644',
                                                                                                         'sha256': 'c245be1c95270c1c459911844f3b7451f4bddd567e34860a7d521353d8da2783'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_v2.shortcut': {'blob': 'b168910aaae08172dc818ada975e001c6a32866d',
                                                                                                           'bytes': 1368885,
                                                                                                           'mode': '100644',
                                                                                                           'sha256': '34e25efbb0676bdba0cba31b06c38a8e559f4076e084128fdacaacec16c901e1'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/provenance.json': {'blob': 'c7421d8ef11bcb25383415dd5a4b2acc801f4130',
                                                                                         'bytes': 1196,
                                                                                         'mode': '100644',
                                                                                         'sha256': 'c3d7ac7d251b7555caa8af2129b76a6171f26b01a4109068172b64a6b47c4907'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/serialization-model.json': {'blob': '8e23ee84732298d247ed34db19b3023a50069c70',
                                                                                      'bytes': 2243,
                                                                                      'mode': '100644',
                                                                                      'sha256': 'ee9373b024afa1a71a3128daeaad89b728dc10c650822195fdcafe4eb3f5e256'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/v2.cherri': {'blob': '5327c74747acced94193b9f1f35a34dd3f65cef5',
                                                                       'bytes': 141,
                                                                       'mode': '100644',
                                                                       'sha256': 'b096783e0dc591d8a732c9088018743bea4e9124e1464b6bd3efb4a46a3a07d2'},
 'internal/shortcutcompare/testdata/compiled-cache-scopes/v2.json': {'blob': '966329b4079a28fa36b23dd1b399d7341522e991',
                                                                     'bytes': 133011,
                                                                     'mode': '100644',
                                                                     'sha256': 'df3768de9ebf2c6f3bbb9f25e5c997ede2a57d48383394ff7f85305c41623a40'},
 'pro01_cache_output_binding_test.go': {'blob': 'f98b925a6787838fbac42ab9fb2bfba9fa0aa7f1',
                                        'bytes': 11224,
                                        'mode': '100644',
                                        'sha256': 'c7135b94ff510ebe36dd0c0dfc3fefb4c7c3988d0214f559e82edb4673715dab'},
 'skills/cherri-shortcuts/scripts/build.sh': {'blob': '41e0046f9c7ddbb8bfb3dee76d53dfcedb1fc1f4',
                                              'bytes': 4955,
                                              'mode': '100755',
                                              'sha256': '34288885d4a27aac5e4d694db775cf24c27694b78d15cab2dde2abd69a640a1a'},
 'skills/cherri-shortcuts/scripts/prepare-edit.sh': {'blob': '6ebde6600295c665bb4d118bd29736d106317e35',
                                                     'bytes': 5490,
                                                     'mode': '100755',
                                                     'sha256': 'b98651eaecdaa0a483f61fcdc1ffe4d404e862fd4fc6b5fac213316ac5b63a88'},
 'tools/language-acceptance/combined_native_mapping_final_view_test.go': {'blob': '87df0159b432524189f38044debee4ebba739997',
                                                                          'bytes': 3362,
                                                                          'mode': '100644',
                                                                          'sha256': 'ea8279e049defc67c590ff61cbcb00aa9116311e3f378220b9ae25748ec76256'},
 'tools/language-acceptance/combined_native_mapping_test.go': {'blob': 'f6331ee27b1b17a98f4e3b12774706433faf9253',
                                                               'bytes': 1706,
                                                               'mode': '100644',
                                                               'sha256': '159411f5ce6d6ad8713c0708e5ad4879ece49dde9379955d5b10f866169e619a'},
 'tools/language-acceptance/evidence_map.go': {'blob': 'f329542f9b6c2985644b84f4d2371ed07094e0fa',
                                               'bytes': 39657,
                                               'mode': '100644',
                                               'sha256': '10f8da9a8a6e401b0bdc7eb0345e92ce20c571d1c9c7e557442e0f24cc88e3f2'},
 'tools/language-acceptance/execution_audit.go': {'blob': '0c3936b6ba4869139793832a058cf4e9e8e62d35',
                                                  'bytes': 29734,
                                                  'mode': '100644',
                                                  'sha256': 'be8b57b404d53996ba163537bc8e12032d41b4a6708667fc81958099744a5fbb'},
 'tools/language-acceptance/final_gate_native_mapping_scope_test.go': {'blob': '0503291d9270c0699965b0def3e93d470db23a26',
                                                                       'bytes': 6479,
                                                                       'mode': '100644',
                                                                       'sha256': 'e9366684f1b75c1bdbdaf9498a45ff6b9bc8d37d536b69137a46f706e7c65c64'},
 'tools/language-acceptance/final_gate_native_routing_test.go': {'blob': '269d759b46e696804cda186222f621af5125fed3',
                                                                 'bytes': 43647,
                                                                 'mode': '100644',
                                                                 'sha256': '69db2a5857e869d68bf5380b6dfd7ac40b6c33e45384992ae9021742d1d07c98'},
 'tools/language-acceptance/final_provenance_execution.go': {'blob': 'f644a602a32abbbfd488d2d0cec5b585ba409bf5',
                                                             'bytes': 109264,
                                                             'mode': '100644',
                                                             'sha256': 'd4743367b916452be4704f0584e4f71abfe09623d0ba0bedbfc83fb5f0fbfc71'},
 'tools/language-acceptance/main.go': {'blob': '93e717545baae3c263e7be1d328bfcdf72f1a720',
                                       'bytes': 76095,
                                       'mode': '100644',
                                       'sha256': 'b5e54612f7fc88bd6b29ca02a45d0d5ba0e9b30339fc229f7c42d51af5bcb769'},
 'tools/language-ai-eval/evaluation_bundle.py': {'blob': '7e0ecad232d3ef9e57957848eeac9404aa24873f',
                                                 'bytes': 37680,
                                                 'mode': '100644',
                                                 'sha256': 'a7b15435fadf1453cd01f1e61d32c2c129552bc905f53df0b9226c3f13cb3cc5'},
 'tools/language-ai-eval/fresh-instance-protocol-v2.md': {'blob': 'd2c7ad56c18eebc4c42eb75d1a4a83cbdb264021',
                                                          'bytes': 12110,
                                                          'mode': '100644',
                                                          'sha256': '0cfe00ef1678c1a63d4cb42c386091f24ce3f7340ce96eafc9db03cb1bdc4be9'},
 'tools/language-ai-eval/test_evaluation_bundle.py': {'blob': '80469cb200221bb5c777fd7289bfa2987e97dbc5',
                                                      'bytes': 35152,
                                                      'mode': '100644',
                                                      'sha256': 'f19008e7a7de7e3d6c16c827ab2292f26712f3d45df999cb656f2d88bc3da207'},
 'tools/language-ai-eval/testdata/reviewed-guides/provenance.json': {'blob': 'af35af944d7dd763a688175b9ff1f9b60d68b40d',
                                                                     'bytes': 1935,
                                                                     'mode': '100644',
                                                                     'sha256': 'f74d18eb1d0b2a8341c16b265615e0317a07faec9c319a34358aa8ffbe01ded1'},
 'tools/language-ai-eval/testdata/reviewed-guides/v2-reviewed-20261201.md': {'blob': 'c9bddd5db8c6322a91ba730db565f4d7cd193611',
                                                                             'bytes': 9716,
                                                                             'mode': '100644',
                                                                             'sha256': '495c3161a82751a38aceb23346d15bf26286ad4fb54e4589bdb5382d4344fd39'},
 'tools/legacy-parity/main.go': {'blob': '3d512c2574c39b3306d0e92eb263ef1ed6581676',
                                 'bytes': 18786,
                                 'mode': '100644',
                                 'sha256': '0e78fe35677a599d3fdc37ba750bf6be64c43f1ccf1aba9655e04bce5432382d'},
 'tools/p10r15/run_full_go_suite.py': {'blob': 'b457aa89b9071ee2c3c0c3d3a8ed4e796f491d5b',
                                       'bytes': 6243,
                                       'mode': '100644',
                                       'sha256': '4c206f69baae6e6ad65a5546c7a4ab28dd850ab909d53234dd2b223045995384'},
 'tools/p10r15/test_run_full_go_suite.py': {'blob': '00e0326e4ff401a961a462a572f4abae594864c3',
                                            'bytes': 11735,
                                            'mode': '100644',
                                            'sha256': '26e28d2d611ba2b4f3e196cf05f552f904fef42dcf8db652c9842a1295e7bb5a'},
 'tools/p10r15/test_skill_edit_receipts.py': {'blob': '14777d0660005e7664d5592275ea385ec2981de7',
                                              'bytes': 6561,
                                              'mode': '100644',
                                              'sha256': '118c4867b0ec9d6f7bfe65119bb60c2295ef0b12e89e1894ea17c47ec64c9b1a'},
 'tools/shortcuts-simulator-qa/FRESH_TRIGGER_ADMISSION.md': {'blob': 'b8fa2f66989385f7786eec76f923c800cbcfb965',
                                                             'bytes': 6161,
                                                             'mode': '100644',
                                                             'sha256': '9ff4c8ee95fdac284d7b0df976ac6d99505589438278473b1508ec920a6f6cd1'},
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureAdmissionUITests.swift': {'blob': '741e296efd424fa2fba76a8b171d0a0779e20f1a',
                                                                                                 'bytes': 10039,
                                                                                                 'mode': '100644',
                                                                                                 'sha256': '1a60e7a9f805f84648b680a7b04831c2846ee5b8906554d4756d794ec6575e5e'},
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureProfile.swift': {'blob': 'e83a0468b4446c0705112cf17f96ab965ba22c6e',
                                                                                        'bytes': 10309,
                                                                                        'mode': '100644',
                                                                                        'sha256': '9594cf8368280b22733d0f209ed642b90ca63ad8d18b5a121f9856f8f151aab6'},
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureProfileTests.swift': {'blob': '462a98284e42b67494526c764ddccce2f6245655',
                                                                                             'bytes': 11439,
                                                                                             'mode': '100644',
                                                                                             'sha256': '7b5f6b52a29a92ec338547f50dda138eae5f7591c358fd8dfcd5c134bfd8ef2b'},
 'tools/shortcuts-simulator-qa/fresh_trigger_fixture.py': {'blob': '77dff0083465d46cc2790f9dee7b81184f166ca4',
                                                           'bytes': 26870,
                                                           'mode': '100644',
                                                           'sha256': 'f4afbced4aadbd542f1346eb7a899bae8e900998d293d76465d26b980562b55c'},
 'tools/shortcuts-simulator-qa/test_fresh_trigger_fixture.py': {'blob': 'bbb243cdeeeddab9296f612efc6565d2778c3ed5',
                                                                'bytes': 31696,
                                                                'mode': '100644',
                                                                'sha256': '6831a84300d7d197c2e27eabedf1e9c26d173365dc6c5cef0e0a15f6405048e5'}}
EXPECTED_CHANGES = {'.github/workflows/build-test.yml': 'M',
 '.github/workflows/openminis-skill.yml': 'M',
 'cache_blocks_legacy.go': 'M',
 'docs/ai-team/handoffs/cherri-p10r15-pro01-r2-20261201.md': 'A',
 'docs/fork-action-provenance.json': 'M',
 'internal/shortcutcompare/compiled_scopes.go': 'A',
 'internal/shortcutcompare/compiled_scopes_test.go': 'A',
 'internal/shortcutcompare/compiled_sources.go': 'M',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/legacy.cherri': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/legacy.json': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/provenance.json': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes.cherri': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_legacy.shortcut': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_v2.cherri': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/cache-presence-shapes_v2.shortcut': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/r1-original/provenance.json': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/serialization-model.json': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/v2.cherri': 'A',
 'internal/shortcutcompare/testdata/compiled-cache-scopes/v2.json': 'A',
 'pro01_cache_output_binding_test.go': 'A',
 'skills/cherri-shortcuts/scripts/build.sh': 'M',
 'skills/cherri-shortcuts/scripts/prepare-edit.sh': 'M',
 'tools/language-acceptance/combined_native_mapping_final_view_test.go': 'A',
 'tools/language-acceptance/combined_native_mapping_test.go': 'A',
 'tools/language-acceptance/evidence_map.go': 'M',
 'tools/language-acceptance/execution_audit.go': 'M',
 'tools/language-acceptance/final_gate_native_mapping_scope_test.go': 'A',
 'tools/language-acceptance/final_gate_native_routing_test.go': 'M',
 'tools/language-acceptance/final_provenance_execution.go': 'M',
 'tools/language-acceptance/main.go': 'M',
 'tools/language-ai-eval/evaluation_bundle.py': 'M',
 'tools/language-ai-eval/fresh-instance-protocol-v2.md': 'M',
 'tools/language-ai-eval/test_evaluation_bundle.py': 'M',
 'tools/language-ai-eval/testdata/reviewed-guides/provenance.json': 'M',
 'tools/language-ai-eval/testdata/reviewed-guides/v2-reviewed-20261201.md': 'A',
 'tools/legacy-parity/main.go': 'M',
 'tools/p10r15/run_full_go_suite.py': 'M',
 'tools/p10r15/test_run_full_go_suite.py': 'M',
 'tools/p10r15/test_skill_edit_receipts.py': 'A',
 'tools/shortcuts-simulator-qa/FRESH_TRIGGER_ADMISSION.md': 'A',
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureAdmissionUITests.swift': 'A',
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureProfile.swift': 'A',
 'tools/shortcuts-simulator-qa/XcodeProject/UITests/FreshTriggerFixtureProfileTests.swift': 'A',
 'tools/shortcuts-simulator-qa/fresh_trigger_fixture.py': 'A',
 'tools/shortcuts-simulator-qa/test_fresh_trigger_fixture.py': 'A'}
TARGET_PARENTS = ['985f29d05900837e0ee52cb4d865461dd712057b']
COMPONENT_COMMITS = [{'bytes': 753,
  'commit': '0475c8fc6f22e078f377be9ad39282a45e20d305',
  'parents': ['eaeb42426828df8f139e2f6e61814d06cc84b908'],
  'sha256': '23c58b2eba665861bf549c91f315861f8925c52ed8747ea4e7070afa52ae4bd2',
  'tree': '4047d57f93e9ec27d24211edd2c7ee4bcc94d3ec'},
 {'bytes': 913,
  'commit': '0a8dea59ebe1519c86e8fcdb401a40aabe3d76f4',
  'parents': ['3447cb04f7010a41d3d44e33a929303151d52a8b'],
  'sha256': 'e85fd28e721e14a407ecdfd297d187438095673fb52c7149748ed6fee593e04a',
  'tree': 'cd0685c96e2ea8f56599ccc9b454e0cd205908cb'},
 {'bytes': 600,
  'commit': '0af89392c6e7ca975feb22656428cbe0111cdac9',
  'parents': ['930ff95444f19190961665b8f37bf554967748eb'],
  'sha256': '385044a960c147dae5d072a3bc0c6c6a79ad9520ffd40312b7e73bfe0a9fd28c',
  'tree': '7994bd8bf0a132c1cf17b89bbdfb113f70f1d010'},
 {'bytes': 742,
  'commit': '13dd51aca6bda37660d79cd93aa60240f978f7c2',
  'parents': ['948e6970316974f91fa15a41d403fedf549b796d'],
  'sha256': '9a45940f1e48309129412185c42009d3644dd7415d5f4a48125e9b55dd2a2f50',
  'tree': '250fde32e4c86a85251d684339d7c50ba40a75b3'},
 {'bytes': 925,
  'commit': '1cb205d7920b4d571c31dd7f4dbbe7a8dc920ba6',
  'parents': ['1dcc8f5deb03ed53a001fa2759ddff209f4c63b6'],
  'sha256': 'aef04683b442b667045a56dcb4ca72942a4c6ffdcd18ccedb72adc834c1b19f1',
  'tree': '907108db7a519a88d9bda61fc6a34b798f533132'},
 {'bytes': 1014,
  'commit': '3447cb04f7010a41d3d44e33a929303151d52a8b',
  'parents': ['13dd51aca6bda37660d79cd93aa60240f978f7c2'],
  'sha256': '8476444d1c771fca276e65dd9479f5e806d60bb950769f91de9b7b5edde540ff',
  'tree': 'd04ee14c19eb531485b025ac795d206dfccd5028'},
 {'bytes': 545,
  'commit': '3bca3bfac01777e4752ebf35fa92f9fc0d763d5c',
  'parents': ['1cb205d7920b4d571c31dd7f4dbbe7a8dc920ba6'],
  'sha256': 'b03d80660e1e0904cd3c64e02fb7546b228b1d90d57d73d6dce0c982eea307ea',
  'tree': '077a14a94030905cdab8aa848e37caaea3ebd708'},
 {'bytes': 871,
  'commit': '3d1af6aa106b72e7f85b369b84cd7888277514e2',
  'parents': ['eaeb42426828df8f139e2f6e61814d06cc84b908',
              'b94742884c58b975597391d598413e6765b156ef',
              'eb116fd6d0810c26f7c711f07aba1aaa59b11ca3'],
  'sha256': '5ab136e14b5881c829d69ce612099aad7fbd69951f1a716f7ae7666a9d5d4510',
  'tree': '34132cf1fb16d0acb5d8f11d419a5b8edd1c1d62'},
 {'bytes': 721,
  'commit': '45328f6b2729ace360e2f37d90ffc3c361bbef71',
  'parents': ['9020bd76f63aa514ea8c3cae4f386ed9a9af3f61',
              'fcba30b64be5fc6ff617da84612d5f44a836fcb9',
              'b239f83bdabb72c7e5261082355340822d6c9021'],
  'sha256': '86c5363b1b31c75bcd2f8f1649a0232f0f14a178f774b4a4a4b03904f3cc29da',
  'tree': 'd5de0b70bc15acc45cff6a8bb55b6d5affca45e6'},
 {'bytes': 658,
  'commit': '9020bd76f63aa514ea8c3cae4f386ed9a9af3f61',
  'parents': ['ba28d865edf6047c40d2b8520cfcb7533781e6a5'],
  'sha256': 'bbcb478b66b9f450a4c576ff65665f867088a335439040a3e2f2857282c326cb',
  'tree': '996f9da97c57f6fd7c082e92ff5b74249d09bcc9'},
 {'bytes': 805,
  'commit': '930ff95444f19190961665b8f37bf554967748eb',
  'parents': ['45328f6b2729ace360e2f37d90ffc3c361bbef71'],
  'sha256': 'afb8bfb404166738511227fe1f1065d9a81993d0ffadb3ce128958fb40c7619d',
  'tree': '437b8f83f9dd0bebd82e5afdfcfde3a9e883c89f'},
 {'bytes': 736,
  'commit': '948e6970316974f91fa15a41d403fedf549b796d',
  'parents': ['7e688b58d82865920c801e833e69dcaecd2a9b01'],
  'sha256': 'abdb3fc47eed6b7e949efbb984e8e9bcfad149f556107c9ece908edb6dcf407d',
  'tree': '21e1ef5f01bb9a19e2bcb75417ec792e3d3b88a9'},
 {'bytes': 1315,
  'commit': '985f29d05900837e0ee52cb4d865461dd712057b',
  'parents': ['bee4ff967bcb24ba3e1e27f04937f80b86380002',
              'ceac0f07f93d45ee8d5d3fa3a97294798250ba84',
              'f8c9a1379189d332038fc4912d28620d9207fdb1'],
  'sha256': '2a4ef944cf3914ccb1f6b0efe921b15a8ed2d28a5e4802346edc6e2cd2eb2a15',
  'tree': 'b1f668e6ffdf2faecdff2b9aa50f8e8c74d9dfee'},
 {'bytes': 892,
  'commit': 'b239f83bdabb72c7e5261082355340822d6c9021',
  'parents': ['2ff83f19153a94a1853c20a4e97f1d5ebf367fe9'],
  'sha256': '6f181f04adb3585d800e76876a23b5bacdd7dcb96be66567fc1fe2fd9e9b94db',
  'tree': '37d7000a7a76ff82fa8fe69a1843d5f5bb804e61'},
 {'bytes': 778,
  'commit': 'b94742884c58b975597391d598413e6765b156ef',
  'parents': ['2ff83f19153a94a1853c20a4e97f1d5ebf367fe9'],
  'sha256': '02916cbaaa2b9f28a09b76f93c3cc5a9fc418bba7495779a380232930c6951a4',
  'tree': '9b4896346bff294c32069a31044d766b7cd015d8'},
 {'bytes': 494,
  'commit': 'ba28d865edf6047c40d2b8520cfcb7533781e6a5',
  'parents': ['2ff83f19153a94a1853c20a4e97f1d5ebf367fe9'],
  'sha256': '687b60a1c20f7d2495bfedd02e876212c9c29b79633de3e8dc1a78d1c8628e92',
  'tree': '100600cdd04fd3ee32531962d63a6c3aae68290e'},
 {'bytes': 1070,
  'commit': 'bee4ff967bcb24ba3e1e27f04937f80b86380002',
  'parents': ['3d1af6aa106b72e7f85b369b84cd7888277514e2',
              '3bca3bfac01777e4752ebf35fa92f9fc0d763d5c',
              '0a8dea59ebe1519c86e8fcdb401a40aabe3d76f4',
              '45328f6b2729ace360e2f37d90ffc3c361bbef71',
              '0475c8fc6f22e078f377be9ad39282a45e20d305'],
  'sha256': '73551520df1d46be1709fb85f7cfc61d5eedd097f6021f82a4a7b05469eff520',
  'tree': '5e4cfabefb4dbdf6a94ab4d7274352e5194cb9b5'},
 {'bytes': 836,
  'commit': 'ceac0f07f93d45ee8d5d3fa3a97294798250ba84',
  'parents': ['0af89392c6e7ca975feb22656428cbe0111cdac9',
              '0a8dea59ebe1519c86e8fcdb401a40aabe3d76f4'],
  'sha256': '9d445980b6a379a593b352b5b16f5245119b71e0b7fbbd2f03bbd8556e4ca16a',
  'tree': 'feb08f28b1cd1c0155b3e20c2505f54e748cfd54'},
 {'bytes': 841,
  'commit': 'eaeb42426828df8f139e2f6e61814d06cc84b908',
  'parents': ['0c042d4ea3d3c85a374fc510ccb77810d0d6e3f6',
              '7e688b58d82865920c801e833e69dcaecd2a9b01'],
  'sha256': '4af1662e4192cde69793b578069c6cf575627a8cec23d4ce6cc35a2e4634574b',
  'tree': '5a8aa1c44a5442049a75e84c7ae55c77c5316fc8'},
 {'bytes': 717,
  'commit': 'eb116fd6d0810c26f7c711f07aba1aaa59b11ca3',
  'parents': ['1dcc8f5deb03ed53a001fa2759ddff209f4c63b6'],
  'sha256': 'f55371a5bd7c6c0c9ea3ad6ef9420075289d48b4ed5534607692d054c78b7e39',
  'tree': 'd53b353338b95eee5a047f9551d393f73265cbf9'},
 {'bytes': 1172,
  'commit': 'f8c9a1379189d332038fc4912d28620d9207fdb1',
  'parents': ['e346c3a1ad9fe8d8f831b922cd89a96142e9b983'],
  'sha256': '9c3322ac0fbeb9db7fea25d89ec8df54b5ac5bebba83c1ff0a22cb5ec1ca1a26',
  'tree': 'a3e8696bf37f2f2bb2a22a980b7d2285cd937e08'},
 {'bytes': 512,
  'commit': 'fcba30b64be5fc6ff617da84612d5f44a836fcb9',
  'parents': ['b94742884c58b975597391d598413e6765b156ef'],
  'sha256': 'dc731a4f2486e588e84f72d295d05f9a57f34a06dbd8623b5ace9b0e420d55ec',
  'tree': '0cf49a97994411872868e934560c7d35c3d73106'}]
BUNDLE_PREREQUISITES = ['e346c3a1ad9fe8d8f831b922cd89a96142e9b983',
 '2ff83f19153a94a1853c20a4e97f1d5ebf367fe9',
 'eaeb42426828df8f139e2f6e61814d06cc84b908',
 '7e688b58d82865920c801e833e69dcaecd2a9b01',
 '1dcc8f5deb03ed53a001fa2759ddff209f4c63b6']
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
PUSH_SECONDS = 90
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
MAX_FILE_BYTES = 64 * 1024 * 1024
MAX_ARTIFACT_BYTES = 256 * 1024 * 1024
MAX_ARTIFACT_MEMBERS = 2048

helper_path = P/"owned_source_process.py"
helper_bytes = helper_path.read_bytes()
if len(helper_bytes) != 13465 or hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_ORIGINAL_PROCESS_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("source_original_publication_owned_process", helper_path)
owned = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = owned
spec.loader.exec_module(owned)


def require(condition, code):
    if not condition:
        raise owned.OwnerAbort(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
            info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


class PublisherOwner:
    def __init__(self, worktree, output, budget):
        self.worktree, self.out, self.budget = worktree, output, budget
        self.commands = output/"commands"
        self.commands.mkdir(mode=0o700)
        self.rows = []
        self.counter = 0
        # Retain neither environment values nor Git configuration. Managed
        # checkout credentials remain available to Git through its normal
        # HOME/XDG/config location; trace and token environment is not forwarded.
        allowed = ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL",
                   "TMPDIR", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL")
        self.env = {key: os.environ[key] for key in allowed if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false",
                        GIT_CONFIG_NOSYSTEM="1", LC_ALL="C", TZ="UTC")
        self.git_base = ["/usr/bin/git", "--no-replace-objects",
                         "-c", "gc.auto=0", "-c", "maintenance.auto=false",
                         "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false",
                         "-c", "push.followTags=false", "-c", "http.followRedirects=false"]

    def monitor(self):
        self.budget.check()

    def read(self, path):
        self.budget.check()
        path = Path(path)
        before = path.lstat()
        require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
                0 <= before.st_size <= MAX_FILE_BYTES, "BOUNDED_REGULAR_INPUT")
        chunks, size = [], 0
        with path.open("rb") as stream:
            while True:
                self.budget.check()
                chunk = stream.read(1024 * 1024)
                if not chunk:
                    break
                size += len(chunk)
                require(size <= MAX_FILE_BYTES, "INPUT_SIZE_CHANGED")
                chunks.append(chunk)
        raw = b"".join(chunks)
        require(identity(before) == identity(path.lstat()) and len(raw) == before.st_size,
                "INPUT_CHANGED_DURING_READ")
        self.budget.check()
        return raw

    def command(self, label, args, seconds=METADATA_SECONDS, finalizing=False):
        self.budget.check()
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        argv = self.git_base + ["-C", str(self.worktree)] + list(args)
        row = owned.run_owned(argv, cwd=self.worktree, env=self.env,
                              output=self.commands, name=name, budget=self.budget,
                              seconds=seconds, monitor=self.monitor,
                              post_reserve=0 if finalizing else CLOSING_RESERVE_SECONDS)
        self.rows.append(row)
        owned.require_success(row)
        require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("signals", []) == [] and
                row["cleanup"].get("errors", []) == [] and
                row.get("streamHashIncomplete", False) is False and
                all(row[key]["complete"] for key in ("stdout", "stderr")),
                "EXACT_PROCESS_AND_STREAM_CLOSURE")
        return row, self.read(self.commands/(name+".stdout.original"))

    def git(self, *args, finalizing=False):
        return self.command("git", args, finalizing=finalizing)[1]

    def snapshot(self, finalizing=False):
        self.budget.check()
        w = self.worktree
        require(w.resolve(strict=True) == w and (w/".git").is_dir() and not (w/".git").is_symlink(), "ORDINARY_SOURCE_REQUIRED")
        require(not (w/".git/objects/info/alternates").exists() and not (w/".git/info/grafts").exists(), "NO_ALTERNATES_OR_GRAFTS")
        require(not self.git("replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        metadata = {}
        for key, args in (("head", ("rev-parse", "HEAD")), ("tree", ("rev-parse", "HEAD^{tree}")),
                          ("branch", ("branch", "--show-current")), ("status", ("status", "--porcelain=v1", "--untracked-files=all"))):
            raw = self.git(*args, finalizing=finalizing).decode()
            metadata[key] = raw if key == "status" else raw.strip()
        tracked = {}
        listing = self.git("ls-tree", "-rz", "--full-tree", "HEAD", finalizing=finalizing)
        for index, line in enumerate(listing.split(b"\0")):
            if not line:
                continue
            self.budget.check()
            if index % 128 == 0:
                self.monitor()
            left, name = line.split(b"\t", 1)
            mode, kind, blob = left.decode().split()
            name = name.decode()
            require(kind == "blob" and mode in ("100644", "100755", "120000"), "TRACKED_FILE_KIND")
            path = w/name
            info = path.lstat()
            if mode == "120000":
                require(stat.S_ISLNK(info.st_mode), "TRACKED_LINK_KIND")
                raw = os.fsencode(os.readlink(path))
            else:
                require(stat.S_ISREG(info.st_mode) and bool(info.st_mode & 0o111) == (mode == "100755"), "TRACKED_FILE_MODE")
                raw = self.read(path)
            require(hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == blob, "PHYSICAL_GIT_BLOB_MISMATCH")
            tracked[name] = {"mode": mode, "blob": blob, "bytes": len(raw), "sha256": sha(raw)}
        metadata["trackedPhysicalInputs"] = tracked
        return metadata




def tree_rows(raw):
    result = {}
    for item in raw.split(bytes([0])):
        if not item:
            continue
        left, path = item.split(bytes([9]), 1)
        mode, kind, digest = left.decode().split()
        name = path.decode()
        require(kind == "blob" and mode in ("100644", "100755", "120000") and
                name not in result and not name.startswith("/") and
                all(part not in ("", ".", "..") for part in name.split("/")),
                "EXACT_SAFE_TREE_ENTRY")
        result[name] = {"mode": mode, "blob": digest}
    return result


def context(budget):
    budget.check()
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and
            env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and
            env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]{0,19}", env.get("GITHUB_RUN_ID", "")) is not None and
            re.fullmatch(r"[a-f0-9]{40}", env.get("GITHUB_SHA", "")) is not None and
            env.get("GITHUB_WORKFLOW_SHA") == env["GITHUB_SHA"] and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY+"/"+WORKFLOW+"@"+CONTROLLER_REF,
            "EXACT_PUBLICATION_CREATE_EVENT")
    require(platform.system() == "Linux" and os.getuid() != 0, "UNPRIVILEGED_LINUX_OWNER")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    event_info = event_path.lstat()
    require(stat.S_ISREG(event_info.st_mode) and not event_path.is_symlink() and
            0 < event_info.st_size <= 1024 * 1024, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_info) == identity(event_path.lstat()), "STABLE_CREATE_EVENT")
    event = json.loads(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_BRANCH_EVENT")
    workspace, temporary = (Path(env[key]) for key in ("GITHUB_WORKSPACE", "RUNNER_TEMP"))
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
                not path.is_symlink(), "REAL_RUNNER_ROOT")
    controller, producer = workspace/"controller", workspace/"producer"
    require(Path(__file__).resolve().parents[3] == controller and
            controller.resolve(strict=True) == controller and
            producer.resolve(strict=True) == producer and controller != producer,
            "DISTINCT_ORDINARY_CHECKOUTS")
    output = temporary/('cherri-coherent-m4-original-publish-'+env["GITHUB_RUN_ID"]+"-1")/"evidence"
    require(not output.parent.exists(), "FRESH_PUBLICATION_OUTPUT")
    output.mkdir(parents=True, mode=0o700)
    return {"runId": env["GITHUB_RUN_ID"], "runAttempt": 1,
            "controllerSha": env["GITHUB_SHA"], "controller": controller,
            "producer": producer, "output": output, "eventRaw": event_raw,
            "workflowRef": env["GITHUB_WORKFLOW_REF"], "workflowSha": env["GITHUB_WORKFLOW_SHA"]}


def seal(owner, report, result_pin):
    owner.budget.check()
    rows, total = [], 0
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        info = path.lstat()
        if stat.S_ISDIR(info.st_mode):
            continue
        name = path.relative_to(owner.out).as_posix()
        require(".git" not in path.relative_to(owner.out).parts and
                name not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                stat.S_ISREG(info.st_mode) and not path.is_symlink() and
                len(rows) < MAX_ARTIFACT_MEMBERS and info.st_size <= MAX_FILE_BYTES and
                total + info.st_size <= MAX_ARTIFACT_BYTES, "SAFE_CLOSED_PUBLICATION_ARTIFACT")
        raw = owner.read(path)
        rows.append({"path": name, "bytes": len(raw), "sha256": sha(raw)})
        total += len(raw)
    authority = {key: report[key] for key in ("runId", "runAttempt", "controllerSha",
                                             "source", "sourceTree", "target", "targetTree", "targetRef")}
    manifest_pin = owned.original(owner.out/"artifact-manifest.original.json", {
        "schema": "cherri-source-original-object-publication-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "tokensOrGitConfigurationRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-source-original-object-publication-summary/1", **authority,
        "status": report["status"], "result": result_pin, "manifest": manifest_pin,
        "goExecuted": False, "nativeAcceptance": False, "formalAcceptance": False})
    owner.budget.check()


def main():
    os.umask(0o077)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=CLOSING_RESERVE_SECONDS) as budget:
        ctx = context(budget)
        out = ctx["output"]
        owner = PublisherOwner(ctx["producer"], out, budget)
        failures = []
        before_source = before_controller = after_source = after_controller = None
        before_ref = after_ref = None
        push_attempted = push_passed = False
        result_pin = None
        owned.original(out/"event.original.json", ctx["eventRaw"])
        owned.original(out/"publisher.original.py", owner.read(P/"publish.py"))
        owned.original(out/"helper.original.py", helper_bytes)
        owned.original(out/"workflow.original.yml", owner.read(ctx["controller"]/WORKFLOW))
        owned.original(out/"invocation.original.json", {
            "schema": "cherri-source-original-object-publication-invocation/1",
            "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
            "source": SOURCE, "sourceTree": SOURCE_TREE, "target": TARGET,
            "targetTree": TARGET_TREE, "targetRef": TARGET_REF,
            "workflowRef": ctx["workflowRef"], "workflowSha": ctx["workflowSha"],
            "uid": os.getuid(), "gid": os.getgid(), "publisherSHA256": sha(owner.read(P/"publish.py")),
            "helperSHA256": HELPER_SHA256, "wholeSeconds": WHOLE_SECONDS,
            "metadataSeconds": METADATA_SECONDS, "pushSeconds": PUSH_SECONDS,
            "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
            "managedCheckoutCredentialRetainedOnlyByCheckout": True,
            "environmentOrGitConfigurationArchived": False})
        try:
            owner.worktree = ctx["controller"]
            before_controller = owner.snapshot()
            owned.original(out/"controller-before.original.json", before_controller)
            require(before_controller["head"] == ctx["controllerSha"] and
                    before_controller["head"] != SOURCE and before_controller["status"] == "" and
                    len(before_controller["trackedPhysicalInputs"]) == 8578, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_SOURCE_PARENT_CONTROLLER")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_CONTROLLER_PATHS")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and len(before_source["trackedPhysicalInputs"]) == 8574,
                    "EXACT_UNCHANGED_DETACHED_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            bundle_path = P/'coherent-M4.original.bundle'
            bundle = owner.read(bundle_path)
            require(len(bundle) == BUNDLE_BYTES and sha(bundle) == BUNDLE_SHA256, "EXACT_FROZEN_SOURCE_OBJECT_BUNDLE")
            owned.original(out/"bundle.original.bundle", bundle)
            header = bundle.split(bytes([10, 10]), 1)[0].decode()
            require([line[1:].split(" ", 1)[0] for line in header.splitlines() if line.startswith("-")] ==
                    BUNDLE_PREREQUISITES, "EXACT_FROZEN_BUNDLE_PREREQUISITES")
            for prerequisite in BUNDLE_PREREQUISITES:
                owner.git("merge-base", "--is-ancestor", prerequisite, SOURCE)
            owner.git("bundle", "verify", str(bundle_path))
            require(owner.git("bundle", "list-heads", str(bundle_path)).decode().strip().split() ==
                    [TARGET, BUNDLE_REF], "ONE_EXACT_ORIGINAL_BUNDLE_HEAD")
            owner.git("fetch", "--no-tags", "--no-write-fetch-head", str(bundle_path), BUNDLE_REF)
            commit = owner.git("cat-file", "commit", TARGET)
            require(len(commit) == RAW_COMMIT_BYTES and sha(commit) == RAW_COMMIT_SHA256 and
                    hashlib.sha1(b"commit "+str(len(commit)).encode()+bytes([0])+commit).hexdigest() == TARGET,
                    "EXACT_ORIGINAL_COMMIT_BYTES_AND_IDENTITY")
            owned.original(out/"target-commit.original.txt", commit)
            commit_lines = commit.split(bytes([10, 10]), 1)[0].splitlines()
            require([line.decode() for line in commit_lines if line.startswith(b"tree ")] ==
                    ["tree "+TARGET_TREE] and
                    [line.decode() for line in commit_lines if line.startswith(b"parent ")] ==
                    ["parent "+parent for parent in TARGET_PARENTS],
                    "EXACT_PRECONSTRUCTED_TREE_AND_ORDERED_PARENTS")
            for original in COMPONENT_COMMITS:
                component = owner.git("cat-file", "commit", original["commit"])
                require(len(component) == original["bytes"] and sha(component) == original["sha256"] and
                        hashlib.sha1(b"commit "+str(len(component)).encode()+bytes([0])+component).hexdigest() ==
                        original["commit"], "EXACT_PRESERVED_COMPONENT_COMMIT_BYTES")
                component_lines = component.split(bytes([10, 10]), 1)[0].splitlines()
                require([line.decode() for line in component_lines if line.startswith(b"tree ")] ==
                        ["tree "+original["tree"]] and
                        [line.decode() for line in component_lines if line.startswith(b"parent ")] ==
                        ["parent "+parent for parent in original["parents"]],
                        "EXACT_COMPONENT_TREE_AND_ORIGINAL_PARENTS")
                owned.original(out/("component-"+original["commit"]+".commit.original.txt"), component)
            require(len(PRODUCTS) == 45 and set(EXPECTED_CHANGES) == set(PRODUCTS) and
                    sorted(EXPECTED_CHANGES.values()) == ['A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M', 'M'],
                    "EXACT_45_REVIEWED_SOURCE_CHANGE_ROLES")
            require(sorted(owner.git("diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                                     "-r", SOURCE, TARGET).decode().splitlines()) ==
                    sorted(status+"\t"+name for name, status in EXPECTED_CHANGES.items()),
                    "ONLY_45_REVIEWED_SOURCE_CHANGES")
            source_rows = before_source["trackedPhysicalInputs"]
            require(all((name in source_rows) == (status == "M")
                        for name, status in EXPECTED_CHANGES.items()), "EXACT_SOURCE_PREIMAGE_MEMBERSHIP")
            target_rows = tree_rows(owner.git("ls-tree", "-rz", "--full-tree", TARGET))
            expected_names = set(source_rows) | {
                name for name, status in EXPECTED_CHANGES.items() if status == "A"}
            require(len(target_rows) == 8600 and set(target_rows) == expected_names,
                    "FULL8600_EXACT_TARGET_INVENTORY")
            for name, row in target_rows.items():
                expected = PRODUCTS[name] if name in PRODUCTS else source_rows[name]
                require(row == {key: expected[key] for key in ("mode", "blob")}, "EXACT_TARGET_TREE_ROW")
            for name, expected in PRODUCTS.items():
                raw = owner.git("cat-file", "blob", expected["blob"])
                require(len(raw) == expected["bytes"] and sha(raw) == expected["sha256"] and
                        hashlib.sha1(b"blob "+str(len(raw)).encode()+bytes([0])+raw).hexdigest() == expected["blob"],
                        "EXACT_ACCEPTED_ORIGINAL_PRODUCT_BYTES")
            owned.original(out/"target-tree.original.json", target_rows)
            before_ref = owner.git("ls-remote", "--heads", REMOTE, TARGET_REF)
            owned.original(out/"target-ref-before.original.txt", before_ref)
            require(before_ref == b"", "TARGET_REF_MUST_BE_ABSENT")
            push_attempted = True
            owner.command("publish-original", [
                "push", "--porcelain", "--no-follow-tags",
                "--force-with-lease="+TARGET_REF+":", REMOTE, TARGET+":"+TARGET_REF],
                seconds=PUSH_SECONDS)
            push_passed = True
        except BaseException as error:
            failures.append({"stage": "publication", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out/"source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source,
                            "ALL8574_SOURCE_FILES_AND_HEAD_UNCHANGED")
                    owner.worktree = ctx["controller"]
                    after_controller = owner.snapshot(finalizing=True)
                    owned.original(out/"controller-after.original.json", after_controller)
                    require(before_controller is not None and after_controller == before_controller,
                            "COMPLETE_CONTROLLER_UNCHANGED")
                except BaseException as error:
                    failures.append({"stage": "source-closure", "type": type(error).__name__, "message": str(error)})
                if push_attempted:
                    try:
                        owner.worktree = ctx["producer"]
                        after_ref = owner.git("ls-remote", "--heads", REMOTE, TARGET_REF, finalizing=True)
                        owned.original(out/"target-ref-after.original.txt", after_ref)
                        require(after_ref.decode().strip().split() == [TARGET, TARGET_REF],
                                "EXACT_PUBLISHED_ORIGINAL_REF_READBACK")
                    except BaseException as error:
                        failures.append({"stage": "ref-readback", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE",
                                     "signal": budget.cancel_signal})
                passed = not failures and push_attempted and push_passed and before_ref == b"" and after_ref is not None
                report = {
                    "schema": "cherri-source-original-object-publication/1", "status": "PASS" if passed else "FAIL",
                    "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                    "source": SOURCE, "sourceTree": SOURCE_TREE, "target": TARGET,
                    "targetTree": TARGET_TREE, "targetRef": TARGET_REF,
                    "bundleSHA256": BUNDLE_SHA256, "originalCommitSHA256": RAW_COMMIT_SHA256,
                    "orderedTargetParents": TARGET_PARENTS, "componentCommits": COMPONENT_COMMITS,
                    "bundlePrerequisites": BUNDLE_PREREQUISITES,
                    "sourceFileCount": 8574, "targetFileCount": 8600,
                    "pushAttempted": push_attempted, "pushCommandPassed": push_passed,
                    "sourceUnchanged": before_source is not None and before_source == after_source,
                    "controllerUnchanged": before_controller is not None and before_controller == after_controller,
                    "processes": owner.rows, "wholeOwnerSeconds": WHOLE_SECONDS,
                    "elapsedSeconds": time.monotonic()-budget.started,
                    "metadataSeconds": METADATA_SECONDS, "pushSeconds": PUSH_SECONDS,
                    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
                    "failures": failures, "sourceCommitCreated": False,
                    "goExecuted": False, "generatorExecuted": False, "nativeAcceptance": False,
                    "formalAcceptance": False, "credentialOrGitConfigurationRetained": False}
                with budget.defer():
                    owned.original(out/"branch-result.original.json", {
                        "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                        "source": SOURCE, "target": TARGET, "targetRef": TARGET_REF,
                        "beforeAbsent": before_ref == b"" if before_ref is not None else None,
                        "pushAttempted": push_attempted, "pushCommandPassed": push_passed,
                        "after": None if after_ref is None else after_ref.decode(),
                        "retryExecuted": False, "otherRemoteRefRequested": False})
                    result_pin = owned.original(out/"result.original.json", report)
                seal(owner, report, result_pin)
        print(json.dumps({"result": str(out/"result.original.json"), **result_pin,
                          "status": report["status"], "target": TARGET, "targetRef": TARGET_REF}), flush=True)
        return 0 if report["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
