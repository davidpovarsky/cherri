"""Explicit GCP AMD64 execution binding for the preserved public routes.
No GitHub event or Oracle identity is synthesized. This module executes no child.
"""
from pathlib import Path
import hashlib,json,os,platform,pwd,re,shutil,socket,stat
HOST_ID="host_d9371d7904a92eba"
RUNTIME=Path("/mnt/development/tooling/cherri-go1.24.13-linux-amd64/go")
SEED=Path("/mnt/development/projects/agent-workspaces/cherri-p10r15-final-d4e5f45c-20261130/cache-amd64/gomod")
BOOTSTRAP=Path("/mnt/development/projects/evidence/cherri-gcp-bootstrap-20261130-01/result.original.json")
MODULE_SEED=Path("/mnt/development/projects/evidence/cherri-gcp-public-modules-d4e5f45-20261130-01/result.original.json")
BOOTSTRAP_SHA="ecef17eb4a7ee3ea4d74f825170006d499024f62e3a150253c9adfc563ffb9d2"
MODULE_SEED_SHA="42f1d6d13e48fa2958f2e8e11466a229df1ee0dc0bd3a5ac7f3400f5c09ca5aa"
TOOLS={'bin/go': {'bytes': 14327489, 'sha256': '84a0e87421e4cc48036b48ee32374de17479b7f8592822dcc57c93aa3ff337a7'}, 'bin/gofmt': {'bytes': 2926077, 'sha256': 'a59ea679748488c066579f525672abc840cc387d27eabc7100e30aba9e55218c'}, 'pkg/tool/linux_amd64/test2json': {'bytes': 2393560, 'sha256': '3da2c10bdfc9661385b50d0bf77644e4f8c930decfb6e186ee6751ed31885658'}, 'pkg/tool/linux_amd64/compile': {'bytes': 21165764, 'sha256': '793a5bed984dfe32210faaec36903ae1ab0b14953b172208b07a5369b2f0bc2b'}, 'pkg/tool/linux_amd64/link': {'bytes': 6230794, 'sha256': 'daef945dd4393fc6131a077d2bbc9870b861315ea37eb472e6157eab5c5059dc'}}
DEPENDENCIES={'go.mod': {'bytes': 1752, 'sha256': '34c29861931deaf11572abd63be752e5edbad045fad721f9d7c7b33dce016f53', 'blob': '67badf935b469116947d5bb4f428caced8d64d34'}, 'go.sum': {'bytes': 11884, 'sha256': '8128f7aca3ed35d26eced1b2b2e3fc2f0e942f1c46b94c27d6c023991e1d3f5c', 'blob': '00552c157626f542aee6906578955f7ded0ebf4c'}, 'third_party/go-plist/.github/workflows/ci.yml': {'bytes': 421, 'sha256': 'fbf056e183286beca6477eeee74aa4fff3d96d177b0b7aef2b42a59d4d9ab000', 'blob': 'ef5b651fd0667d10bd20cdb604819b86581b08de'}, 'third_party/go-plist/.gitignore': {'bytes': 276, 'sha256': '05b785f505cacf4b2d18e691e5efcfc38e63d9e4c6949df2215ce791f65242f5', 'blob': '3743b34676b4b5b00b37b20c8fba51b8d3ddfda7'}, 'third_party/go-plist/.gitlab-ci.yml': {'bytes': 725, 'sha256': '69b6fce721d1cfb547cfdd37c2c8617201519b21674c7cdc1ccef5088d7e0fa6', 'blob': '11d6dbf73eefb7a69d702404d92ea6b138e534c1'}, 'third_party/go-plist/LICENSE': {'bytes': 3304, 'sha256': '20d9b7d9372369484ecadae229d3e3efee8029b259e11c9a1b07d2e0a3c82e39', 'blob': '9f6012f32b2efc11291d2cddf62b3713e2ff4e50'}, 'third_party/go-plist/LOCAL_PATCH.md': {'bytes': 1899, 'sha256': '09432c5ffdc4d88b1cfd8d4ba60b498c904ef5c70d2a6d736941176a1327ece2', 'blob': '73da05665432c3901759038908f6b92a7030f4c5'}, 'third_party/go-plist/README.md': {'bytes': 530, 'sha256': '3b88045f51764f96b0382f271cac1851d1f29564de2eace6fe9bec1181429e36', 'blob': 'd751c062e1aa9eb62e1c48c62d2f12be62ebb7c5'}, 'third_party/go-plist/UPSTREAM_SHA256.json': {'bytes': 5939, 'sha256': '55365d860a7c134ff35fd7d9090b498fcccbb8f53c90cd9d6bc6ffeb31eac660', 'blob': '77de6026301261b518a9a3c88e05497ed4f87037'}, 'third_party/go-plist/bplist.go': {'bytes': 609, 'sha256': 'fe831fbcb63ada54d32a11fac2985a4ded833548f6058e098285badcb361d6af', 'blob': '962793a9f2703118f224dabb912aae457f628539'}, 'third_party/go-plist/bplist_date_precision_test.go': {'bytes': 2229, 'sha256': '697ea194595bac9d4eb5b33a2c58c7a5be8546e74f4a5aa4e437245b93a1cb42', 'blob': '3b1fc1f18c7b4f5792fde7e382de9c85b42faf66'}, 'third_party/go-plist/bplist_generator.go': {'bytes': 7526, 'sha256': 'a14c3ecedd7263327a17d3d9da62a51119bb7cb5c1e09ae34de18d7f20ab868b', 'blob': '999f8a2928a6d32e56d2f0c9790613b915187e48'}, 'third_party/go-plist/bplist_parser.go': {'bytes': 11305, 'sha256': 'd9953c87989b45bcfb51bc14ed6eeb454cbb3571a1c64aff4bb84ef485c93010', 'blob': '8b41fff60a50c02586a78a577804049e1ba87b02'}, 'third_party/go-plist/bplist_test.go': {'bytes': 4694, 'sha256': '00bdf32a85db393e40d56f9ef668097fd56dce1efd99f4c256be252bfc285131', 'blob': '9883ca138aea1e84b25c9970376180c6efea970b'}, 'third_party/go-plist/cmd/experimental/plait/plait.go': {'bytes': 1365, 'sha256': '14c0c96bd5566ee94fdb956300db0c071aaf1fe08615560c83f06c0c842119ce', 'blob': 'fbbbfcca126923e4cd98b3b2da670ab1addd58ec'}, 'third_party/go-plist/cmd/experimental/plait/web/index.html': {'bytes': 826, 'sha256': '63ec71f49c6c368d86ac45f2d64a05e154bf3c634a0b077dbab982d4ab1a601d', 'blob': '5e415ada1fe4bf4b7cd9fb1e85fe24db1142827f'}, 'third_party/go-plist/cmd/experimental/plait/web/ply.js': {'bytes': 1172, 'sha256': 'afdf67c5f8062fd344e560463253270de35a459522d7fcf06357895f1ddb8871', 'blob': '128da48164ef7b6949469f17c08157df6b548abb'}, 'third_party/go-plist/cmd/experimental/plait/web/ply_exec.js': {'bytes': 13853, 'sha256': 'ee63ce2dc28846ac522a86b603a36264ccf345fb6f7b738aadb0b7d4003e057d', 'blob': 'a93d935fcca908b5b72445d48143c59cc5aa9eb9'}, 'third_party/go-plist/cmd/ply/README.md': {'bytes': 3685, 'sha256': '16c185838332f2ec8c3c6f30dfb762d89aa7ee99d9b7bf2fd20fea02b116d8da', 'blob': 'cdd579f3ccc782223e44972f4bf0bc0a9f0a240f'}, 'third_party/go-plist/cmd/ply/ply.go': {'bytes': 9457, 'sha256': 'a91d348a003fc8390b8d6c008eaba73be0339f2274e8aa569c41242b1f24ecf2', 'blob': '057dd6841d9620b953e639c25b02b2744b042d39'}, 'third_party/go-plist/cmd/ply/prettyprint.go': {'bytes': 2394, 'sha256': 'd360ab15b48e6da70debc16520ab5c583d543f31b8d998ab5f5593886f8cb1bc', 'blob': 'be75e6bd932a135a2af283176f523ef1e51fd481'}, 'third_party/go-plist/common_data_for_test.go': {'bytes': 50226, 'sha256': 'a8685ed7f6c049255168a9896e07831e5b9b51ec8ba4ad10d67e15906aa6e794', 'blob': '4fedd041c87b03cac9dee7f727f80a2edd555e4f'}, 'third_party/go-plist/decode.go': {'bytes': 4058, 'sha256': 'b1b12b28a5e21d3ae4823efd38e87e41a88751d1ba3f0fad5b191dfe1004d877', 'blob': '4c6466771532b4d9e1766026defccb8e5c94b01e'}, 'third_party/go-plist/decode_test.go': {'bytes': 7196, 'sha256': '034031e60d8526a45e454080ae63d4a5e5b56e36119dffff9f27610f4c296892', 'blob': 'adccbcb6b14063312ea07c86badb45e20fd07f36'}, 'third_party/go-plist/doc.go': {'bytes': 347, 'sha256': '6371663e6d6df9ebf1b3952a586f8a8208100a02dc2b6f3102e63b555c03799d', 'blob': '457e60b60b752ada39a93d60f2fee41d8f15ed6e'}, 'third_party/go-plist/dump_test.go': {'bytes': 3132, 'sha256': '263a2056bef03d8408fce6a4eb15675ec750dd93db6d82204fa223ac270ccf09', 'blob': '5732296e109df62b142a1015822c5524f6da0505'}, 'third_party/go-plist/encode.go': {'bytes': 3948, 'sha256': 'd1a93cb630c7a12bd8f9d0da74dd94d799da8aa8c48c7e72c4632c32a01387a9', 'blob': 'f81309b5834e9ab0f0057060e99b2af4e90931cd'}, 'third_party/go-plist/encode_test.go': {'bytes': 4680, 'sha256': 'c299cb2f9dea9672022c7add52294916f603c71dfc04f434650700c24016b2d6', 'blob': '0c2614260fd07d7a3f1cd40df5652f050727020c'}, 'third_party/go-plist/example_custom_marshaler_test.go': {'bytes': 898, 'sha256': 'bb52f52e3363aebbb6817dcf5e8da8b5c51ad77f0d7bc47fa9206d3298aa64ed', 'blob': 'd8e8f69d1bea28384334b12808b75346a218c1b2'}, 'third_party/go-plist/fuzz.go': {'bytes': 215, 'sha256': '50b6ffbb921ad3a08fa63c644bb0de2cb3f8436ffde23f617fde98beca163649', 'blob': '18a3b4b9e02c543292dcbfb75fbbc58e53f02af4'}, 'third_party/go-plist/go.mod': {'bytes': 218, 'sha256': 'c82cd5b5579d83db1ba908f04184b56c04fb4a9052042e832ce68f7adc739335', 'blob': 'fb957fa992f5693928caaaf8591dc48e2cabcee6'}, 'third_party/go-plist/go.sum': {'bytes': 591, 'sha256': '3b36a790d99717b4291b7a13827f5efc8aba2d4c1973b33b4626a0060caa51cc', 'blob': 'dd7775de947edd1a2fa644d9780aa215e3a2b01f'}, 'third_party/go-plist/go16_test.go': {'bytes': 238, 'sha256': '5e5dda0d6a5e7a80f7bd9a2518eac8f5fab3630b046d6dc3bcb5e6f5a9056b8e', 'blob': '3de460ab0951a8fc23da4a2d3c83544f0db16e1a'}, 'third_party/go-plist/go17_test.go': {'bytes': 132, 'sha256': '8a3e50d398a2bab482fa4e62d646b183aa45e3b42311ccc955f69d35de5648f3', 'blob': 'fa9eb71b3e46788272c205ef189cdacc4fe5cb4d'}, 'third_party/go-plist/internal/cmd/tabler/tabler.go': {'bytes': 562, 'sha256': 'a4c9c51e0f04e2b092d96ac4e101119aead5bd96fa5f9040d2f61aefd57cc55f', 'blob': '91db19873c8272970d915870cb9dbab26f0652a8'}, 'third_party/go-plist/invalid_bplist_test.go': {'bytes': 12869, 'sha256': '68eb4e50998e4cef8f07b8b77355ea84324c1ffcd7b4553f3748f8a46c1b1d00', 'blob': '365f4f5c1cd229274caf53b49de354f77ec6fad2'}, 'third_party/go-plist/invalid_text_test.go': {'bytes': 2169, 'sha256': '6a4897771e333ec1b3a04bd6333e85ccaf2edcc4556083985c6fea3a5aadedf2', 'blob': '19c273290f55dc1c6e235cb08fd919224c766e69'}, 'third_party/go-plist/marshal.go': {'bytes': 5277, 'sha256': '7fffa4030fa797c7c81dd44249527ce4bd27b7d1b74c84088fc4596738e288b9', 'blob': '0b9c08fca39b0ed4b8372903534ae5e063eafcdc'}, 'third_party/go-plist/marshal_test.go': {'bytes': 1875, 'sha256': '595b1c3ee8132ea45f424168f11e148ef2b2b1f5804f96cef8d3c296c9f23804', 'blob': '450990947933ef414f4ecd5f8e484c6e72821ae7'}, 'third_party/go-plist/must.go': {'bytes': 763, 'sha256': '505b4521de914fe560157a75f9d03f9f4facfd1928fc3cf545ab6dddc49f91c4', 'blob': '2c2523d9739d5289b84f552a4af10a45da83b055'}, 'third_party/go-plist/plist.go': {'bytes': 2040, 'sha256': '1b38553db4a1f94152ac45077828a87c4a311de394c62f85947549686e9e996e', 'blob': '8883e1c7692481538e7ae74879007f6a76b4ff09'}, 'third_party/go-plist/plist_types.go': {'bytes': 2787, 'sha256': '803ab672ad23f8f0ec0301efac27dbc5a18089d07b06693386d19368099b5d47', 'blob': '9836364473a81ca76edac39e448ab58fefffc9b9'}, 'third_party/go-plist/testdata/xml_unusual_cases/s01.plist': {'bytes': 99, 'sha256': '329c54af991d2947215edd51fc7765f065964a45ac3b6d0a9bd3ed4a32acfd08', 'blob': '4af4b17b080161becb416b78e2bd7c309ed6fb07'}, 'third_party/go-plist/testdata/xml_unusual_cases/s02.plist': {'bytes': 94, 'sha256': 'c74cad11acea9c433faaa3dc5a6c48fbabb26de886cdd5416607056b41bd52f3', 'blob': '7e2e4e19f140a581937edde0babdc9b5eda0f081'}, 'third_party/go-plist/testdata/xml_unusual_cases/s03.plist': {'bytes': 75, 'sha256': '20bbdb83e90bee0c6dead9db7cbabe2066f7b231b0f77d9f544391c625133506', 'blob': '93d6216e9253447e623b28d141fe87b343e41f97'}, 'third_party/go-plist/testdata/xml_unusual_cases/s04.plist': {'bytes': 88, 'sha256': '4e27b39d8a49dd84f83173959bb634f71a7d6fb936ed77b47b9e05454431cb92', 'blob': 'a47cf85b0ccc5f83fd927793f18fd5329de3d659'}, 'third_party/go-plist/testdata/xml_unusual_cases/s05.plist': {'bytes': 86, 'sha256': '3e48d24476d2d16ebe8a42c7d18931e8d28e5478d57db1ee53d24fda9ff96a8f', 'blob': '225ee10cf6da4fae84cbab084d40392945f99765'}, 'third_party/go-plist/testdata/xml_unusual_cases/s06.plist': {'bytes': 83, 'sha256': 'a90b4bf3bf3748d1454e320616e34abcfc113fc0df0d1b365504d7a6b7b38a9e', 'blob': '26a969ce90004020614aef50f8c1e1869d0e1980'}, 'third_party/go-plist/testdata/xml_unusual_cases/s07.plist': {'bytes': 83, 'sha256': '2d25472871a2075f55fde47fa448ddf321c4f791f1869818060659cbe20f68c8', 'blob': 'dd2006a651d35bcf9d4127a6719b14f9e800efec'}, 'third_party/go-plist/testdata/xml_unusual_cases/s08.plist': {'bytes': 84, 'sha256': 'ace3382910ee6437da65d459d713c5b09a01732b22b8e5a81eaa32a69ff2458e', 'blob': '2acad53d557eb563174af3d2aecf30daa38de145'}, 'third_party/go-plist/testdata/xml_unusual_cases/s09.plist': {'bytes': 97, 'sha256': '02bbb2e65383e02d658ce551ff979f1723a56c2cfbfca304a5c21e8d45ef2d42', 'blob': 'a57572c814bf1b458afbdea3d533c5a937890ea8'}, 'third_party/go-plist/testdata/xml_unusual_cases/s10.plist': {'bytes': 125, 'sha256': 'dfb1b4d25b73ab76e84240e65cf4ccd61f88e0417eb88788de58cec44de07d3c', 'blob': '91c0f1747b3a91d7eb42247174ccfaa70c06b51d'}, 'third_party/go-plist/testdata/xml_unusual_cases/s11.plist': {'bytes': 184, 'sha256': 'af3223e57e733419c34dc91167b9c9a7735bde4ed08cae13bb09ac8bff8c6a0c', 'blob': '2e50d31d7b884a40fe4ce8be08abff9f08d9b613'}, 'third_party/go-plist/text_generator.go': {'bytes': 4872, 'sha256': '70d27387ef665e9f94871a887f702e5608a39eeb5d97ac025511c4c9e839423c', 'blob': 'd71f02bbc84b3fdfbf64f96e70e9151945bba92a'}, 'third_party/go-plist/text_parser.go': {'bytes': 12516, 'sha256': 'd175169082a4c3f5e333feb4937d9f3ec5161e2f30b77740bb89a485a7611d64', 'blob': '564018329bbb4522bfb8c2b095e7763d02b6a788'}, 'third_party/go-plist/text_tables.go': {'bytes': 1446, 'sha256': '585a642a5c59927cf37503c4da904e59dda481b2a08f8707cf30759e72137a99', 'blob': '2bdd7ba9f542e4cdb21d484290ce5cc6a8595686'}, 'third_party/go-plist/text_test.go': {'bytes': 824, 'sha256': '6651ae6f2a326fa5f462a6ac253592f2813ae321a8c9aeffdd4fa7da9eb732be', 'blob': '86c1acf925773649aa7008b24e591b94acba99c6'}, 'third_party/go-plist/typeinfo.go': {'bytes': 4278, 'sha256': '0cc4887cec21c3377c7077472edcb3a0b4a9dc3d71ae8f7cba4982c4bc5f4257', 'blob': 'f0b920f8a8166ecb85f4d776cf9cee45d5c56392'}, 'third_party/go-plist/unmarshal.go': {'bytes': 7866, 'sha256': '163178d083b61b43cc9f315903c00e908cebf1dbe837cf496c2d17fca2f81fa3', 'blob': '63b4b1d5906f57bfe679eb4bc50c268afc37dc87'}, 'third_party/go-plist/unmarshal_test.go': {'bytes': 889, 'sha256': 'a845592be3f2eb83001bcf1577367e9785be264a55723dbe69308e711c7d4d9b', 'blob': 'c673793c29808b0b71ae561fb31ca40739fb2620'}, 'third_party/go-plist/util.go': {'bytes': 413, 'sha256': '8dfda143eada5b65bd2c4b438336ce132080866b1cac2f5b66160616de65cd3c', 'blob': 'd4e437a4fb424583bedf45586e27e62a7892245b'}, 'third_party/go-plist/xml_generator.go': {'bytes': 3630, 'sha256': 'd417a85326d416f04bdc479f424758bb6a79c81b8e2b00162b22c87920bd168e', 'blob': '30597c160165885d93c441569fa466c4b094fdf4'}, 'third_party/go-plist/xml_parser.go': {'bytes': 4684, 'sha256': 'e0371f9b2d4245aa17455304035ee39deb06f37271d97e814229ff2d5a33ced7', 'blob': '7415ef3e078ea303b35c847c0b96fef0a86b24f1'}, 'third_party/go-plist/xml_test.go': {'bytes': 1534, 'sha256': 'c721ada5ec34f493cd53abd0b577e0c6754dad192f90eba88719383efa298b96', 'blob': 'd08f7864027d31769dc7b6c4c310aa1796c1598e'}, 'third_party/go-plist/zerocopy.go': {'bytes': 304, 'sha256': '15defbbd2c5dd2feae7d2134b21f9f8a98761323961300d7d5f2f4e2a4e950c6', 'blob': '999f401b7e12bf4fbb83ebb6a3fb9169418c8606'}, 'third_party/go-plist/zerocopy_appengine.go': {'bytes': 136, 'sha256': '58dc42bffbb7817089d056d1e58a77d1379ecf26acd0565dd81759698342fc8b', 'blob': 'dbd9a1acfd030639f5f1f1c67614ed461757ff72'}}

def require(condition, message):
    if not condition:
        raise RuntimeError(message)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def json_bytes(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()

def strict_json(raw):
    def unique(pairs):
        value = {}
        for key, item in pairs:
            require(key not in value, "DUPLICATE_JSON_KEY")
            value[key] = item
        return value
    return json.loads(raw, object_pairs_hook=unique,
        parse_constant=lambda value: (_ for _ in ()).throw(ValueError("NONFINITE_JSON")))

def regular_bytes(path, check, owned=True):
    check()
    first = path.lstat()
    require(stat.S_ISREG(first.st_mode) and first.st_nlink == 1 and
            (first.st_uid == os.getuid() if owned else first.st_uid in (0, os.getuid()))
            and first.st_size <= 128*1024**2, "OWNED_REGULAR_BOUNDED_CACHE_FILE")
    data = bytearray()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024**2), b""):
            check()
            data.extend(chunk)
    last = path.lstat()
    fields = ("st_dev","st_ino","st_mode","st_uid","st_gid","st_size","st_mtime_ns","st_ctime_ns")
    require(all(getattr(first,k) == getattr(last,k) for k in fields) and len(data) == first.st_size,
            "CACHE_FILE_CHANGED_DURING_READ")
    return bytes(data), {k:getattr(first,k) for k in fields}

def cache_inventory(root, check, monitor):
    require(root.resolve(strict=True) == root and root.is_dir() and not root.is_symlink(),
            "EXACT_MODULE_CACHE_ROOT")
    rows, pending, total = [], [root], 0
    while pending:
        check()
        directory = pending.pop()
        before = directory.lstat()
        require(stat.S_ISDIR(before.st_mode) and before.st_uid == os.getuid(),
                "OWNED_MODULE_CACHE_DIRECTORY")
        with os.scandir(directory) as entries:
            paths = sorted((Path(e.path) for e in entries), key=lambda p:p.name)
        for path in paths:
            check()
            require(len(rows) < 200000, "BOUNDED_MODULE_CACHE_INVENTORY")
            if len(rows) % 128 == 0:
                monitor()
            relative = path.relative_to(root).as_posix()
            require(all(p not in ("", ".", "..", ".git") for p in Path(relative).parts),
                    "CLOSED_MODULE_CACHE_MEMBER")
            info = path.lstat()
            if stat.S_ISDIR(info.st_mode):
                pending.append(path)
            else:
                require(stat.S_ISREG(info.st_mode), "NO_LINK_OR_SPECIAL_CACHE_MEMBER")
                raw, meta = regular_bytes(path, check)
                total += len(raw)
                rows.append({"path":relative, "kind":"file", "bytes":len(raw),
                             "sha256":sha(raw), "physical":meta})
        after = directory.lstat()
        fields = ("st_dev","st_ino","st_mode","st_uid","st_gid","st_mtime_ns","st_ctime_ns")
        require(all(getattr(before,k) == getattr(after,k) for k in fields),
                "CACHE_DIRECTORY_CHANGED_DURING_READ")
        rows.append({"path":directory.relative_to(root).as_posix(), "kind":"directory",
                     "physical":{k:getattr(after,k) for k in fields}})
    rows.sort(key=lambda row:row["path"])
    require(len({r["path"] for r in rows}) == len(rows), "UNIQUE_CACHE_MEMBERS")
    return {"schema":"cherri.immutable-public-module-cache/1", "root":str(root),
            "files":rows, "fileCount":sum(r["kind"] == "file" for r in rows),
            "totalBytes":total}

def require_exact_cache(root, expected, check, monitor):
    actual = cache_inventory(root, check, monitor)
    require(actual == expected and actual["fileCount"] > 0, "EXACT_IMMUTABLE_MODULE_CACHE")
    return actual

def runtime(argv,role):
    args=list(argv[1:])
    if args and args[0]=="--retain":args=args[1:]
    require(len(args)==3 and args[0]=="--binding" and re.fullmatch("[0-9a-f]{64}",args[2]),"EXACT_GCP_BINDING_ARGV")
    path=Path(args[1])
    require(path.is_absolute() and path.resolve(strict=True)==path and not path.is_symlink(),"CANONICAL_EXECUTION_BINDING")
    raw,_=regular_bytes(path,lambda:None)
    require(len(raw)<=2*1024**2 and sha(raw)==args[2],"EXACT_BOUNDED_RUNTIME_BINDING")
    value=strict_json(raw)
    fields={"schema","status","role","executionId","source","tree","parents","sourceFileCount","controller","controllerTree","controllerBranch","workspace","sourcePath","temporary","outputName"}
    require(type(value)is dict and set(value)==fields and value["schema"]=="cherri-gcp-public-execution-binding/1" and value["status"]=="BOUND" and value["role"]==role,"CLOSED_GCP_EXECUTION_BINDING")
    require(role in ("public3","public_regression80") and re.fullmatch("cherri-gcp-[a-z0-9-]{1,100}",value["executionId"]),"UNIQUE_EXPLICIT_GCP_EXECUTION")
    require(all(type(value[k])is str and re.fullmatch("[0-9a-f]{40}",value[k]) for k in ("source","tree","controller","controllerTree")),"EXACT_SOURCE_AND_CONTROLLER_IDENTITIES")
    require(type(value["parents"])is list and value["parents"] and all(type(p)is str and re.fullmatch("[0-9a-f]{40}",p) for p in value["parents"]),"ORDERED_SOURCE_PARENTS")
    require(type(value["sourceFileCount"])is int and value["sourceFileCount"]>0 and re.fullmatch("probe/cherri-p10r15-[a-z0-9-]+",value["controllerBranch"]) and re.fullmatch("cherri-[a-z0-9-]{1,100}",value["outputName"]),"EXACT_SOURCE_COUNT_AND_NAMES")
    require(platform.system()=="Linux" and platform.machine()=="x86_64" and socket.gethostname()=="development-server" and os.getuid()==1001 and os.getgid()==1002,"EXACT_AUTHORIZED_GCP_AMD64_OWNER")
    workspace,temporary=Path(value["workspace"]),Path(value["temporary"])
    for p,prefix in ((workspace,Path("/mnt/development/projects/agent-workspaces")),(temporary,Path("/mnt/development/projects/evidence"))):
        require(p.is_absolute() and prefix in p.parents and p.resolve(strict=True)==p and p.is_dir() and p.stat().st_uid==1001 and p.stat().st_gid==1002,"CANONICAL_OWNED_GCP_ROOT")
    source,controller=Path(value["sourcePath"]),workspace/"controller"
    require(source.is_absolute() and Path("/mnt/development/projects/agent-workspaces") in source.parents and source.parent==workspace.parent and source.stat().st_uid==1001 and source.stat().st_gid==1002,"EXACT_REVIEWED_SOURCE_SIBLING_PATH")
    for p in (source,controller):
        require(p.resolve(strict=True)==p and p.is_dir() and not p.is_symlink() and (p/".git").is_dir() and not(p/".git").is_symlink() and not(p/".git/objects/info/alternates").exists() and not(p/".git/info/grafts").exists(),"ORDINARY_SEPARATE_GCP_CHECKOUTS")
    require(workspace!=temporary and source!=controller and source not in controller.parents and controller not in source.parents,"DISTINCT_SOURCE_CONTROLLER_AND_EVIDENCE")
    require(RUNTIME.resolve(strict=True)==RUNTIME and SEED.resolve(strict=True)==SEED and RUNTIME.is_dir() and SEED.is_dir() and SEED.stat().st_uid==1001,"EXACT_NATIVE_RUNTIME_AND_SEED_ROOTS")
    prefix="tools/ci/distinct_functions/" if role=="public3" else "tools/ci/public_regression80/"
    require(Path(__file__).resolve(strict=True)==controller/(prefix+"gcp_runtime.py"),"EXACT_REVIEWED_GCP_RUNTIME_LOCATION")
    output=temporary/value["outputName"]
    ctx={"binding":value,"bindingRaw":raw,"bindingSHA256":sha(raw),"bindingPath":path,"source":source,"controller":controller,"workspace":workspace,"temporaryRoot":temporary,"output":output,"moduleCache":SEED,"runtime":RUNTIME,"go":RUNTIME/"bin/go","executionId":value["executionId"],"controllerSHA":value["controller"],"controllerTree":value["controllerTree"],"hostId":HOST_ID}
    return ctx

def environment(ctx,build_cache,temporary,gopath):
    return {"PATH":str(RUNTIME/"bin")+":/usr/local/bin:/usr/bin:/bin","HOME":pwd.getpwuid(1001).pw_dir,"LANG":"C.UTF-8","LC_ALL":"C.UTF-8","TZ":"UTC","PYTHONDONTWRITEBYTECODE":"1","GOMAXPROCS":"2","GOFLAGS":"-p=2 -mod=readonly","GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","GIT_NO_REPLACE_OBJECTS":"1","GIT_OPTIONAL_LOCKS":"0","GIT_TERMINAL_PROMPT":"0","GOMODCACHE":str(SEED),"GOCACHE":str(build_cache),"GOPATH":str(gopath),"TMPDIR":str(temporary),"GOTMPDIR":str(temporary)}

def preparations(ctx,check):
    rows={}
    for name,path,digest,expected_status in (("bootstrap",BOOTSTRAP,BOOTSTRAP_SHA,"PASS_EXACT_SOURCE_AND_PINNED_RUNTIME_PREPARATION_ONLY"),("moduleSeed",MODULE_SEED,MODULE_SEED_SHA,"PASS_PUBLIC_MODULE_PREPARATION_ONLY")):
        raw,meta=regular_bytes(path,check)
        require(sha(raw)==digest,"ORIGINAL_GCP_PREPARATION:"+name)
        result=strict_json(raw)
        require(result["status"]==expected_status and result["oldOracleAccess"]is False and result["testExecutions"]==0,"PREPARATION_ONLY_AUTHORITY:"+name)
        rows[name]={"path":str(path),"bytes":len(raw),"sha256":sha(raw),"physical":meta}
    raw,_=regular_bytes(MODULE_SEED,check);seed=strict_json(raw)
    require(seed["before"]==seed["after"] and seed["caches"]["gomod"]==str(SEED),"EXACT_VERIFIED_MODULE_SEED")
    for name in ("go.mod","go.sum"):
        body,_=regular_bytes(ctx["source"]/name,check)
        require(len(body)==seed["after"][name]["bytes"] and sha(body)==seed["after"][name]["sha256"],"CURRENT_MODULE_INPUT_MATCHES_ACTUAL_SEED:"+name)
    toolrows={}
    for rel,pin in TOOLS.items():
        p=RUNTIME/rel;raw,meta=regular_bytes(p,check,owned=False)
        require(len(raw)==pin["bytes"] and sha(raw)==pin["sha256"],"EXACT_GCP_AMD64_RUNTIME:"+rel)
        toolrows[rel]={"path":str(p),"bytes":len(raw),"sha256":sha(raw),"physical":meta}
    rows["tools"]=toolrows
    return rows

def dependency_closure(source_snapshot):
    selected={p:r for p,r in source_snapshot["files"].items() if p in ("go.mod","go.sum") or p.startswith("third_party/go-plist/")}
    require(set(selected)==set(DEPENDENCIES) and len(selected)==66,"COMPLETE_66_LOCAL_DEPENDENCY_CLOSURE")
    for p,pin in DEPENDENCIES.items():
        actual=selected[p]
        require(actual["bytes"]==pin["bytes"] and actual["sha256"]==pin["sha256"] and actual["blob"]==pin["blob"],"EXACT_LOCAL_REPLACEMENT_SOURCE:"+p)
    return {"files":selected,"fileCount":66,"localPlistFiles":64,"sha256":sha(json_bytes(selected))}
