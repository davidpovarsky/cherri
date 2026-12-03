"""NEW root-package scope for the bounded official module-proxy intake.

No module source is carried in the controller. The reviewed parent owns this
single child, original streams, deadline, cache lock and process-group cleanup.
All dependency requests finish before the parent's unchanged offline Go test.
"""
from pathlib import Path
import base64
import datetime
import hashlib
import http.client
import io
import json
import os
import re
import signal
import ssl
import stat
import sys
import time
import urllib.parse
import zipfile

START = time.monotonic()
CHILD_SECONDS = 600
HTTP_SECONDS = 15
INFO_RESPONSE_MAX_BYTES = 65536
REDIRECT_LIMIT = 3
FILE_COUNT = 9480
TOTAL_BYTES = 529751469
ENDPOINT_COUNT = 123
PSEUDO_VERSION = re.compile(r"^v[0-9]+\.(0\.0-|\d+\.\d+-([^+]*\.)?0\.)\d{14}-[A-Za-z0-9]+(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$")
MANIFEST_SCHEMA = 'cherri-root-go-official-module-manifest/1'

def require(ok, code):
    if not ok:
        raise RuntimeError(code)

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def identity(path):
    s = path.lstat()
    return (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid, s.st_nlink,
            s.st_size, s.st_mtime_ns, s.st_ctime_ns)

def check():
    require(time.monotonic() < START + CHILD_SECONDS, "DEPENDENCY_CHILD_DEADLINE")

def cancel(signum, frame):
    raise RuntimeError("DEPENDENCY_CHILD_SIGNAL_%d" % signum)

def regular(path, limit):
    check()
    before = identity(path)
    require(stat.S_ISREG(before[2]) and not path.is_symlink() and before[5] == 1 and
            0 <= before[6] <= limit, "BOUNDED_REGULAR_DEPENDENCY_INPUT")
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
    try:
        opened = os.fstat(fd)
        require((opened.st_dev, opened.st_ino, opened.st_mode, opened.st_uid, opened.st_gid,
                 opened.st_nlink, opened.st_size, opened.st_mtime_ns, opened.st_ctime_ns) == before,
                "OPENED_DEPENDENCY_INPUT_IDENTITY")
        parts, size = [], 0
        while True:
            check()
            part = os.read(fd, min(65536, limit + 1 - size))
            if not part:
                break
            size += len(part)
            require(size <= limit, "DEPENDENCY_INPUT_SIZE_BOUND")
            parts.append(part)
        after = os.fstat(fd)
        require((after.st_dev, after.st_ino, after.st_mode, after.st_uid, after.st_gid,
                 after.st_nlink, after.st_size, after.st_mtime_ns, after.st_ctime_ns) == before,
                "DEPENDENCY_FD_INPUT_UNCHANGED")
    finally:
        os.close(fd)
    raw = b"".join(parts)
    require(identity(path) == before and len(raw) == before[6], "DEPENDENCY_PATH_INPUT_UNCHANGED")
    return raw, before

def owned_directory(path):
    require(path.is_absolute() and path.resolve(strict=True) == path and not path.is_symlink(),
            "CANONICAL_OWNED_DEPENDENCY_DIRECTORY")
    row = identity(path)
    require(stat.S_ISDIR(row[2]) and row[3] == os.getuid(), "OWNED_DEPENDENCY_DIRECTORY")

def safe_relative(relative):
    require(isinstance(relative, str) and relative and not relative.startswith("/") and
            "\\" not in relative and "\n" not in relative and "\r" not in relative and
            all(part not in ("", ".", "..") for part in relative.split("/")),
            "SAFE_DEPENDENCY_RELATIVE_PATH")

def create(root, relative, raw, mode=0o600):
    safe_relative(relative)
    parent = root
    owned_directory(parent)
    for part in relative.split("/")[:-1]:
        parent = parent / part
        if not parent.exists():
            parent.mkdir(mode=0o700)
        owned_directory(parent)
    path = root / relative
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
    try:
        position = 0
        while position < len(raw):
            count = os.write(fd, raw[position:position + 65536])
            require(count > 0, "COMPLETE_DEPENDENCY_ORIGINAL_WRITE")
            position += count
        os.fchmod(fd, mode)
        os.fsync(fd)
        row = os.fstat(fd)
        require(stat.S_ISREG(row.st_mode) and row.st_uid == os.getuid() and row.st_nlink == 1 and
                row.st_size == len(raw) and stat.S_IMODE(row.st_mode) == mode,
                "EXACT_CREATED_DEPENDENCY_FILE")
    finally:
        os.close(fd)
    return {"path": str(path), "bytes": len(raw), "sha256": digest(raw), "mode": mode}

def record(root, relative, value):
    raw = (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode()
    return create(root, relative, raw)

def no_duplicate_keys(items):
    result = {}
    for key, value in items:
        require(key not in result, "DUPLICATE_DEPENDENCY_JSON_KEY")
        result[key] = value
    return result

def canonical_info(raw, version):
    """Go 1.24.13 RevInfo + writeDiskStat, for the pinned RFC3339 records."""
    value = json.loads(raw, object_pairs_hook=no_duplicate_keys)
    require(isinstance(value, dict) and value.get("Version") == version, "EXACT_PROXY_INFO_VERSION")
    timestamp = value.get("Time")
    require(isinstance(timestamp, str), "PROXY_INFO_TIME")
    match = re.fullmatch(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?(Z|[+-]\d\d:\d\d)", timestamp)
    require(match is not None, "BOUNDED_PROXY_RFC3339_TIME")
    datetime.datetime.fromisoformat(timestamp.replace("Z", "+00:00"))
    fraction = (match.group(2) or "").rstrip("0")
    zone = "Z" if match.group(3) in ("Z", "+00:00", "-00:00") else match.group(3)
    normalized_time = match.group(1) + ("." + fraction if fraction else "") + zone
    canonical = {"Version": version, "Time": normalized_time}
    origin = value.get("Origin")
    if origin is not None:
        require(isinstance(origin, dict), "PROXY_INFO_ORIGIN_OBJECT")
        normalized_origin = {}
        for key in ("VCS", "URL", "Subdir", "Hash", "TagPrefix", "TagSum", "Ref", "RepoSum"):
            item = origin.get(key, "")
            require(isinstance(item, str), "PROXY_INFO_ORIGIN_STRING")
            if key in ("TagPrefix", "TagSum") or (key == "Ref" and PSEUDO_VERSION.fullmatch(version)):
                continue
            if item:
                normalized_origin[key] = item
        canonical["Origin"] = normalized_origin
    text = json.dumps(canonical, ensure_ascii=False, separators=(",", ":"))
    # encoding/json.Marshal escapes these characters even in ordinary strings.
    return text.replace("&", "\\u0026").replace("<", "\\u003c").replace(">", "\\u003e").replace("\u2028", "\\u2028").replace("\u2029", "\\u2029").encode()

def h1(entries):
    summary = b"".join((digest(raw) + "  " + name + "\n").encode()
                       for name, raw in sorted(entries.items()))
    return "h1:" + base64.b64encode(hashlib.sha256(summary).digest()).decode()

def unescape_module(value):
    require(re.fullmatch(r"[A-Za-z0-9!./_~+-]+", value) is not None, "ESCAPED_MODULE_PATH")
    require(re.search(r"!(?![a-z])", value) is None, "EXACT_MODULE_CASE_ESCAPE")
    return re.sub(r"!([a-z])", lambda match: match.group(1).upper(), value)

def proxy_url(path):
    safe_relative(path)
    require(path.startswith("cache/download/") and "/@v/" in path and
            path.endswith((".mod", ".info", ".zip")), "IMMUTABLE_PROXY_ENDPOINT_KIND")
    relative = path.removeprefix("cache/download/")
    require(re.fullmatch(r"[A-Za-z0-9!./_~+@-]+", relative) is not None, "SAFE_PROXY_ENDPOINT_CHARACTERS")
    return "https://proxy.golang.org/" + urllib.parse.quote(relative, safe="/!@+.-_")

def endpoint(value, initial):
    parsed = urllib.parse.urlsplit(value)
    require(parsed.scheme == "https" and parsed.username is None and parsed.password is None and
            parsed.port is None and not parsed.fragment, "OFFICIAL_HTTPS_DEPENDENCY_URL")
    require(parsed.hostname in ("proxy.golang.org", "storage.googleapis.com"), "OFFICIAL_DEPENDENCY_HOST")
    if parsed.hostname == "proxy.golang.org":
        require(not parsed.query and parsed.path == urllib.parse.urlsplit(initial).path,
                "EXACT_PROXY_ENDPOINT_NO_FALLBACK")
    else:
        require(parsed.path.startswith("/proxy-golang-org-prod/"), "OFFICIAL_PROXY_STORAGE_BUCKET")
    return parsed

def fetch(out, private, number, relative, expected):
    """One logical official GET; at most three official redirects, no retry."""
    initial = proxy_url(relative)
    current = initial
    maximum = INFO_RESPONSE_MAX_BYTES if relative.endswith(".info") else expected["bytes"]
    for hop in range(REDIRECT_LIMIT + 1):
        check()
        parsed = endpoint(current, initial)
        prefix = "http/%03d-%d" % (number, hop)
        request = {"schema": "cherri-official-module-get/1", "moduleCachePath": relative,
                   "initialURL": initial, "hop": hop, "host": parsed.hostname,
                   "path": parsed.path, "urlSHA256": digest(current.encode()),
                   "method": "GET", "retry": False, "credentialHeaders": False,
                   "startedMonotonic": time.monotonic(), "requestSeconds": HTTP_SECONDS}
        record(out, prefix + ".request.original.json", request)
        connection = None
        finish = {"completeBody": False, "status": None, "errorType": None}
        data = None
        redirect = None
        request_deadline = min(START + CHILD_SECONDS, time.monotonic() + HTTP_SECONDS)
        signal.setitimer(signal.ITIMER_REAL, max(0.001, request_deadline - time.monotonic()))
        try:
            connection = http.client.HTTPSConnection(parsed.hostname,
                timeout=min(HTTP_SECONDS, START + CHILD_SECONDS - time.monotonic()),
                context=ssl.create_default_context())
            path = parsed.path + ("?" + parsed.query if parsed.query else "")
            connection.request("GET", path, headers={"Accept-Encoding": "identity",
                "User-Agent": "cherri-focused-go-pinned-dependency-intake/1"})
            response = connection.getresponse()
            finish["status"] = response.status
            finish["contentLength"] = response.getheader("Content-Length")
            finish["contentEncoding"] = response.getheader("Content-Encoding")
            require(finish["contentEncoding"] in (None, "identity"), "UNCOMPRESSED_OFFICIAL_RESPONSE")
            if response.status in (301, 302, 303, 307, 308):
                location = response.getheader("Location")
                require(isinstance(location, str) and len(location) <= 8192 and hop < REDIRECT_LIMIT,
                        "BOUNDED_OFFICIAL_REDIRECT")
                redirect = urllib.parse.urljoin(current, location)
                target = endpoint(redirect, initial)
                finish["redirect"] = {"host": target.hostname, "path": target.path,
                                      "urlSHA256": digest(redirect.encode()), "queryRetained": False}
                finish["bodyNotReadForRedirect"] = True
            else:
                limit = maximum if response.status == 200 else INFO_RESPONSE_MAX_BYTES
                length = finish["contentLength"]
                if length is not None:
                    require(re.fullmatch(r"[0-9]+", length) is not None and int(length) <= limit,
                            "OFFICIAL_RESPONSE_DECLARED_BOUND")
                parts, total = [], 0
                while True:
                    check()
                    part = response.read(min(65536, limit + 1 - total))
                    if not part:
                        break
                    parts.append(part)
                    total += len(part)
                    require(total <= limit, "OFFICIAL_RESPONSE_ACTUAL_BOUND")
                data = b"".join(parts)
                finish["body"] = create(private, prefix + ".body.original", data)
                finish["bodyRetainedOutsideArtifact"] = True
                finish["completeBody"] = True
                require(length is None or len(data) == int(length), "OFFICIAL_RESPONSE_COMPLETE_LENGTH")
                require(response.status == 200, "OFFICIAL_DEPENDENCY_HTTP_FAILURE")
            require(time.monotonic() < request_deadline, "OFFICIAL_HTTP_DEADLINE")
        except BaseException as error:
            finish["errorType"] = type(error).__name__
            raise
        finally:
            if connection is not None:
                connection.close()
            signal.setitimer(signal.ITIMER_REAL, max(0.001, START + CHILD_SECONDS - time.monotonic()))
            finish["finishedMonotonic"] = time.monotonic()
            record(out, prefix + ".response.original.json", finish)
        if redirect is not None:
            current = redirect
            continue
        require(data is not None and finish["completeBody"], "ORIGINAL_OFFICIAL_RESPONSE_REQUIRED")
        return data
    raise RuntimeError("OFFICIAL_REDIRECT_BOUND")

def snapshot(root):
    result, total = {}, 0
    for path in sorted(root.rglob("*")):
        check()
        require(not path.is_symlink(), "NO_DEPENDENCY_CACHE_SYMLINK")
        if path.is_dir():
            owned_directory(path)
            continue
        raw, row = regular(path, TOTAL_BYTES)
        require(row[3] == os.getuid(), "OWNED_DEPENDENCY_CACHE_FILE")
        total += len(raw)
        require(total <= TOTAL_BYTES and len(result) < FILE_COUNT, "COMPLETE_DEPENDENCY_CACHE_BOUND")
        result[str(path.relative_to(root))] = {"bytes": len(raw), "sha256": digest(raw), "mode": stat.S_IMODE(row[2])}
    return {"files": result, "bytes": total}

def main():
    os.umask(0o077)
    require(len(sys.argv) == 7, "EXACT_DEPENDENCY_ARGUMENTS")
    manifest_path, cache, out, source = [Path(value) for value in sys.argv[1:5]]
    manifest_sha, run_id = sys.argv[5:7]
    require(re.fullmatch(r"[0-9a-f]{64}", manifest_sha) and re.fullmatch(r"[1-9][0-9]*", run_id),
            "ACTUAL_PARENT_BINDINGS")
    for path in (cache, out.parent, source, manifest_path.parent):
        owned_directory(path)
    require(cache.name == "gomod" and cache.parent.name == "cache" and
            out.name == "official-module-acquisition" and out.parent.name == "evidence" and
            out.parent.parent == cache.parent.parent and
            out.parent.parent.name == "consumer-focused-go-" + run_id + "-1",
            "SAME_EXCLUSIVE_PARENT_NAMESPACE")
    require(not out.exists(), "CREATE_ONLY_DEPENDENCY_EVIDENCE")
    out.mkdir(mode=0o700)
    private = cache.parent / "module-response-originals"
    require(not private.exists(), "CREATE_ONLY_PRIVATE_DEPENDENCY_ORIGINALS")
    private.mkdir(mode=0o700)
    owned_directory(private)
    result = {"schema": "cherri-root-go-official-module-acquisition/1", "status": "FAIL",
              "runIdFromActualParent": run_id, "networkUsed": False, "endpointAttempts": 0,
              "requiredEndpoints": ENDPOINT_COUNT, "childSeconds": CHILD_SECONDS,
              "perHTTPSeconds": HTTP_SECONDS, "redirectLimit": REDIRECT_LIMIT,
              "cacheFiles": FILE_COUNT, "cacheBytes": TOTAL_BYTES, "goTestInvocations": 0,
              "dependencyContentsExported": False, "privateResponseRoot": str(private),
              "sourceMutation": False, "credentialsReadOrSent": False, "retry": False,
              "errorType": None, "errorCode": None}
    signal.signal(signal.SIGTERM, cancel)
    signal.signal(signal.SIGINT, cancel)
    signal.signal(signal.SIGALRM, cancel)
    signal.setitimer(signal.ITIMER_REAL, max(0.001, START + CHILD_SECONDS - time.monotonic()))
    inputs = {}
    try:
        require(snapshot(cache) == {"files": {}, "bytes": 0}, "EMPTY_EXCLUSIVE_DEPENDENCY_CACHE")
        raw, state = regular(manifest_path, 1048576)
        require(digest(raw) == manifest_sha, "ACTUAL_PINNED_DEPENDENCY_MANIFEST")
        manifest = json.loads(raw, object_pairs_hook=no_duplicate_keys)
        require(manifest["schema"] == MANIFEST_SCHEMA and manifest["fileCount"] == FILE_COUNT and
                manifest["totalBytes"] == TOTAL_BYTES and manifest["sourceFileCount"] == 1263,
                "EXACT_DEPENDENCY_MANIFEST_SCOPE")
        inputs["manifest"] = {"path": str(manifest_path), "identity": state, "bytes": len(raw), "sha256": digest(raw)}
        self_raw, self_state = regular(Path(__file__).resolve(strict=True), 1048576)
        inputs["acquirer"] = {"path": str(Path(__file__).resolve(strict=True)), "identity": self_state,
                              "bytes": len(self_raw), "sha256": digest(self_raw)}
        sum_raw, sum_state = regular(source/"go.sum", 1048576)
        sum_expected = manifest["sourceFiles"]["go.sum"]
        require(len(sum_raw) == sum_expected["bytes"] and digest(sum_raw) == sum_expected["sha256"],
                "EXACT_ALREADY_REVIEWED_GO_SUM")
        inputs["goSum"] = {"path": str(source/"go.sum"), "identity": sum_state,
                           "bytes": len(sum_raw), "sha256": digest(sum_raw)}
        record(out, "input-identities-before.original.json", inputs)
        sums = {}
        for line in sum_raw.decode().splitlines():
            module, version, checksum = line.split()
            key = (module, version)
            require(key not in sums or sums[key] == checksum, "NO_AMBIGUOUS_GO_SUM")
            sums[key] = checksum
        files = manifest["metadataFiles"]
        modules = manifest["moduleZips"]
        require(isinstance(files, dict) and len(files) == manifest["metadataFileCount"] == 232 and
                isinstance(modules, dict) and len(modules) == manifest["expandedModuleCount"] == 31 and
                manifest["expandedMode"] == 0o444 and manifest["cacheMetadataMode"] == 0o664 and
                manifest["fullBytesHashProjectionSHA256"] ==
                    "795fe802f14fb1e02243f44d27b2d1ee13e9dc2f3771964d1eff70b88a8b6884",
                "EXACT_ROOT_DEPENDENCY_INVENTORY")
        for relative, row in files.items():
            safe_relative(relative)
            require(relative.startswith("cache/download/") and
                    set(row) == {"bytes", "sha256", "mode"} and type(row["bytes"]) is int and
                    0 <= row["bytes"] <= TOTAL_BYTES and re.fullmatch(r"[0-9a-f]{64}", row["sha256"]) and
                    row["mode"] == 0o664, "PINNED_ROOT_CACHE_METADATA_SHAPE")
        endpoints = sorted(relative for relative in files if relative.endswith((".mod", ".info", ".zip")))
        require(len(endpoints) == ENDPOINT_COUNT and manifest["endpointCount"] == ENDPOINT_COUNT and
                sum(path.endswith(".mod") for path in endpoints) == 61 and
                sum(path.endswith(".info") for path in endpoints) == 31 and
                {path for path in endpoints if path.endswith(".zip")} == set(modules),
                "EXACT_ROOT_OFFICIAL_ENDPOINT_SET")
        for relative, row in modules.items():
            escaped_module, filename = relative.removeprefix("cache/download/").split("/@v/")
            version = filename.removesuffix(".zip")
            module = unescape_module(escaped_module)
            require(set(row) == {"path", "version", "h1", "goModH1", "cachePrefix", "zipPrefix",
                                 "expandedFileCount", "bytes", "sha256", "mode"} and
                    row["path"] == module and row["version"] == version and
                    row["cachePrefix"] == escaped_module + "@" + version + "/" and
                    row["zipPrefix"] == module + "@" + version + "/" and
                    type(row["expandedFileCount"]) is int and row["expandedFileCount"] > 0 and
                    row["h1"] == sums[(module, version)] and row["goModH1"] == sums[(module, version + "/go.mod")] and
                    all(row[key] == files[relative][key] for key in ("bytes", "sha256", "mode")),
                    "EXACT_ROOT_MODULE_SUM_AND_PREFIX")
        require(sum(row["expandedFileCount"] for row in modules.values()) + len(files) == FILE_COUNT,
                "EXACT_ROOT_EXPANSION_COUNT")
        staged, checksums = {}, {}
        expanded_bytes = 0
        for index, relative in enumerate(endpoints, 1):
            check()
            result["networkUsed"] = True
            result["endpointAttempts"] = index
            raw = fetch(out, private, index, relative, files[relative])
            escaped_module, filename = relative.removeprefix("cache/download/").split("/@v/")
            version, kind = filename.rsplit(".", 1)
            if kind == "info":
                raw = canonical_info(raw, version)
            elif kind == "mod":
                require(h1({"go.mod": raw}) == sums[(unescape_module(escaped_module), version + "/go.mod")],
                        "OFFICIAL_GO_MOD_SUM_AUTHENTICATED")
            else:
                require(relative in modules, "ONLY_ORIGINAL_ROOT_MODULE_ZIP")
            expected = files[relative]
            require(len(raw) == expected["bytes"] and digest(raw) == expected["sha256"],
                    "OFFICIAL_BYTES_MATCH_ORIGINAL_DEPENDENCY_PIN")
            require(relative not in staged, "EACH_DEPENDENCY_FILE_CREATED_ONCE")
            create(cache, relative, raw, expected["mode"])
            staged[relative] = True
            if kind != "zip":
                continue
            module = modules[relative]
            member_hashes = {}
            with zipfile.ZipFile(io.BytesIO(raw)) as archive:
                members = archive.infolist()
                require(len(members) == len({member.filename for member in members}) == module["expandedFileCount"],
                        "EXACT_ORIGINAL_ROOT_ZIP_MEMBER_COUNT")
                for member in members:
                    check()
                    zipped_name = member.filename
                    safe_relative(zipped_name)
                    require(zipped_name.startswith(module["zipPrefix"]) and not member.is_dir() and
                            not (member.flag_bits & 1) and
                            stat.S_IFMT(member.external_attr >> 16) in (0, stat.S_IFREG) and
                            type(member.file_size) is int and 0 <= member.file_size <= TOTAL_BYTES,
                            "AUTHENTIC_ROOT_ZIP_REGULAR_MEMBER")
                    suffix = zipped_name.removeprefix(module["zipPrefix"])
                    safe_relative(suffix)
                    cache_name = module["cachePrefix"] + suffix
                    safe_relative(cache_name)
                    require(cache_name not in staged and len(staged) < FILE_COUNT,
                            "UNIQUE_BOUNDED_ROOT_CACHE_MEMBER")
                    expanded_bytes += member.file_size
                    require(expanded_bytes + sum(row["bytes"] for row in files.values()) <= TOTAL_BYTES,
                            "ORIGINAL_ROOT_EXPANDED_BYTE_BOUND")
                    member_raw = archive.read(member)
                    require(len(member_raw) == member.file_size, "COMPLETE_ROOT_ZIP_MEMBER")
                    member_hashes[zipped_name] = digest(member_raw)
                    create(cache, cache_name, member_raw, 0o444)
                    staged[cache_name] = True
            summary = b"".join((sha + "  " + name + "\n").encode()
                               for name, sha in sorted(member_hashes.items()))
            checksum = "h1:" + base64.b64encode(hashlib.sha256(summary).digest()).decode()
            require(checksum == module["h1"] == sums[(module["path"], module["version"])],
                    "OFFICIAL_ROOT_ZIP_H1_AUTHENTICATED")
            checksums[relative] = checksum
        require(set(checksums) == set(modules), "ALL_THIRTY_ONE_ROOT_ZIPS_AUTHENTICATED")
        derived_lists = manifest["knownVersions"]
        require(len(derived_lists) == 47, "EXACT_KNOWN_VERSION_LIST_COUNT")
        for relative, versions in sorted(derived_lists.items()):
            require(relative in files and relative.endswith("/@v/list") and
                    isinstance(versions, list) and versions and len(set(versions)) == len(versions) and
                    set(versions) == {Path(path).stem for path in endpoints
                                     if path.startswith(relative.removesuffix("list")) and path.endswith(".mod")},
                    "KNOWN_VERSION_LIST_DERIVED_FROM_PINNED_MOD_SET")
            raw = ("\n".join(versions) + "\n").encode()
            require(len(raw) == files[relative]["bytes"] and digest(raw) == files[relative]["sha256"],
                    "EXACT_ORIGINAL_DERIVED_VERSION_LIST")
            create(cache, relative, raw, files[relative]["mode"])
            staged[relative] = True
        for relative in sorted(set(files) - set(staged)):
            if relative.endswith(".lock"):
                require(relative.removesuffix(".lock") + ".info" in staged, "LOCK_FOR_AUTHENTIC_VERSION")
                raw = b""
            else:
                require(relative.endswith(".ziphash") and relative.removesuffix("hash") in checksums,
                        "ONLY_DERIVED_ORIGINAL_ZIP_HASH_REMAINS")
                raw = checksums[relative.removesuffix("hash")].encode()
            require(len(raw) == files[relative]["bytes"] and digest(raw) == files[relative]["sha256"],
                    "EXACT_ORIGINAL_DERIVED_CACHE_FILE")
            create(cache, relative, raw, files[relative]["mode"])
            staged[relative] = True
        require(len(staged) == FILE_COUNT and set(files).issubset(staged), "ALL_ORIGINAL_ROOT_DEPENDENCY_FILES_CREATED")
        actual = snapshot(cache)
        require(set(actual["files"]) == set(staged) and actual["bytes"] == TOTAL_BYTES and
                all(actual["files"].get(name) == row for name, row in files.items()),
                "COMPLETE_ROOT_CACHE_METADATA_EQUALITY")
        projection = {name: {key: row[key] for key in ("bytes", "sha256")} for name, row in actual["files"].items()}
        projection_raw = (json.dumps(projection, sort_keys=True, separators=(",", ":")) + "\n").encode()
        require(digest(projection_raw) == manifest["fullBytesHashProjectionSHA256"] and
                all(row["mode"] == (0o664 if name.startswith("cache/download/") else 0o444)
                    for name, row in actual["files"].items()), "ALL_9480_ORIGINAL_BYTE_HASH_ROWS_EXACT")
        record(out, "module-cache-after.original.json", actual)
        closing = {}
        for key, before in inputs.items():
            raw, state = regular(Path(before["path"]), 1048576)
            closing[key] = {"path": before["path"], "identity": state, "bytes": len(raw), "sha256": digest(raw)}
        require(closing == inputs, "ALL_DEPENDENCY_INPUT_IDENTITIES_UNCHANGED")
        record(out, "input-identities-after.original.json", closing)
        result["status"] = "PASS_OFFICIAL_EXACT_9480_MODULE_FILES"
        result["cacheSnapshot"] = actual
        result["allInputIdentitiesUnchanged"] = True
    except BaseException as error:
        result["errorType"] = type(error).__name__
        result["errorCode"] = str(error) if type(error) is RuntimeError else "DEPENDENCY_ACQUISITION_REJECTED"
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        result["elapsedSeconds"] = time.monotonic() - START
        if result["elapsedSeconds"] >= CHILD_SECONDS:
            result["status"] = "FAIL"
            result["errorCode"] = "DEPENDENCY_CHILD_DEADLINE"
        record(out, "result.original.json", result)
    print(json.dumps({key: result[key] for key in ("status", "endpointAttempts", "errorCode")}))
    return 0 if result["status"] == "PASS_OFFICIAL_EXACT_9480_MODULE_FILES" else 1

if __name__ == "__main__":
    raise SystemExit(main())
