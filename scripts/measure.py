#!/usr/bin/env python3
"""离线统计 Git 中的 Go 和汇编源码，或复核两次基准的完整结果。"""
import argparse
import io
import math
import statistics
import subprocess
import tarfile
from collections import Counter, defaultdict
from pathlib import Path


def size(rev):
    """按互斥分类统计物理行。保留注释、空白、平台文件和所有测试。"""
    ref = subprocess.check_output(["git", "rev-parse", "--verify", "--end-of-options", rev + "^{commit}"]).strip().decode()
    archive = subprocess.check_output(["git", "archive", "--format=tar", ref])
    lines = Counter()
    with tarfile.open(fileobj=io.BytesIO(archive)) as files:
        for entry in files:
            if not entry.isfile() or not entry.name.endswith((".go", ".s", ".h")):
                continue
            data = files.extractfile(entry).read()
            if entry.name.endswith((".s", ".h")):
                kind = "汇编"
            elif entry.name.endswith("_test.go"):
                kind = "测试与示例"
            elif entry.name.startswith("internal/cmd/"):
                kind = "维护命令"
            elif b"// Code generated" in data:
                kind = "生成代码"
            else:
                kind = "手写库"
            lines[kind] += len(data.splitlines())
    total = sum(lines.values())
    print(ref[:10], *(f"{k} {lines[k]:,}" for k in ("手写库", "测试与示例", "生成代码", "维护命令", "汇编")),
          f"全部 Go {total - lines['汇编']:,}", f"手写库含汇编 {lines['手写库'] + lines['汇编']:,}", f"总计 {total:,}")


ORDERS = {"订单/字段", "订单/整读", "订单/逐行"}


def suite(names):
    if names == ORDERS:
        return "orders"
    root = Path(__file__).resolve().parents[1] / "docs/技术资料/基准实测"
    groups = (
        ("core", "第四轮", 42), ("array", "数组第一轮", 40),
        ("offset", "长文定位", 18), ("replace", "中文替换", 14),
        ("replace", "短词折叠", 19), ("similar", "相似文本", 14),
        ("record", "数值切片", 14), ("fixed", "定长文本", 25),
        ("validate", "长文校验", 24), ("slice", "长片段", 24),
        ("charset", "判码", 30), ("compression", "标识和压缩", 7), ("format", "日期与地址", 8),
        ("archive", "记录压缩", 6),
    )
    # 全量组直接取历史用例名的并集，避免两边恰好都漏测同一项。
    full = len(names) == 223
    expected_all = ORDERS.copy()
    for group, label, size in groups:
        if full and group in ("charset", "compression", "format", "archive"):
            continue
        if not full and len(names) != size:
            continue
        frozen = (root / (label + "优化前.txt")).read_text(encoding="utf-8").splitlines()
        expected = {row.split()[0][9:] for row in frozen if row.startswith("Benchmark")}
        if full:
            expected_all.update(expected)
        elif names == expected:
            return group
    if full and names == expected_all:
        return "all"
    raise ValueError("需要完整的 223 项全量、42 项核心、40 项数组、18 项长文截取、14 或 19 项替换、14 项相似文本、14 项数值切片、25 项定长文本、24 项长文校验、24 项长片段、30 项判码、7 项标识和压缩、8 项日期与地址、6 项记录压缩或 3 项订单用例")


def read(path):
    """逐轮读取 Go 基准。旧记录的一次进程内包含多次测量。"""
    env, samples, block = {}, defaultdict(list), Counter()
    required = {"goos", "goarch", "pkg", "cpu"}
    seen = set()
    for line in path.read_text(encoding="utf-8").splitlines():
        key, _, value = line.partition(": ")
        if key in required or key in ("go", "flags", "benchtime"):
            value = value.strip()
            if not value or key in seen or env.setdefault(key, value) != value:
                raise ValueError(f"环境标记不一致 {path} {key}")
            seen.add(key)
        elif line.startswith("Benchmark"):
            fields = line.split()
            name = fields[0][9:]
            try:
                iterations = int(fields[1])
                t, m, c = (float(fields[fields.index(unit) - 1]) for unit in ("ns/op", "B/op", "allocs/op"))
            except (ValueError, IndexError) as exc:
                raise ValueError(f"缺少基准指标 {path} {name}") from exc
            if iterations < 1 or not (0 < t < math.inf and 0 <= m < math.inf and 0 <= c < math.inf):
                raise ValueError(f"基准指标异常 {path} {name}")
            block[name] += 1
            samples[name].append((t, m, c))
        elif line == "PASS":
            if not required <= seen or set(block) != set(samples) or len(set(block.values())) != 1:
                raise ValueError(f"本轮缺少环境或用例 {path}")
            seen.clear()
            block.clear()
        elif line.strip() and not line.startswith("ok "):
            raise ValueError(f"未通过或未知输出 {path} {line}")
    if seen or block or not samples:
        raise ValueError(f"基准未完整通过 {path}")
    return env, samples


def compare(before, after, count=7, ranges=False, full=False):
    """每项分别取中位数。总耗时比按每个操作执行一次计算。"""
    env, a = read(before)
    current, b = read(after)
    # 历史脚本的两个基线包曾位于 /v3，保留原始记录中的路径并显式列出差异。
    if not full and env.get("pkg") in {"github.com/duolabmeng6/goefun/v3/core",
                                      "github.com/duolabmeng6/goefun/v3/charset"}:
        if current.get("pkg") == env["pkg"].replace("/v3/", "/v2/"):
            print("历史基准路径", env["pkg"], "→", current["pkg"])
            env["pkg"] = current["pkg"]
    if env != current or a.keys() != b.keys() or any(len(v) != count for v in [*a.values(), *b.values()]):
        raise ValueError("两边的运行环境、用例或样本次数不一致")
    group = suite(a.keys())
    if full and group != "all":
        raise ValueError("全量对照需要全部 223 项核心基准")
    print(*env.values(), "每项次数", count)
    print("| 用例 | 优化前 ns/op | 优化后 ns/op | 倍数 | B/op 前 → 后 | 分配次数前 → 后 |" +
          (" 前范围 ns/op | 后范围 ns/op |" if ranges else ""))
    print("| --- | ---: | ---: | ---: | ---: | ---: |" + (" ---: | ---: |" if ranges else ""))
    data = {}
    for key in a:
        (t, m, c), (u, n, d) = [list(map(statistics.median, zip(*v[key]))) for v in (a, b)]
        data[key] = (t, u)
        row = f"| {key} | {t:,.2f} | {u:,.2f} | {t/u:,.2f} | {m:,.0f} → {n:,.0f} | {c:g} → {d:g} |"
        if ranges:
            for side in (a, b):
                times = [item[0] for item in side[key]]
                row += f" {min(times):,.2f} 至 {max(times):,.2f} |"
        print(row)
    if group in ("orders", "offset", "replace", "similar", "record", "fixed", "validate", "slice", "charset", "compression", "format", "archive"):
        return
    if group == "all":
        prefixes = sorted({key.split("/")[0] + "/" for key in data}) + [""]
        threshold = 2
    else:
        prefixes = ("核心", "文本对照", "数组抽样/读取", "数组抽样/移除", "")
        threshold = 100
    for prefix in prefixes:
        pairs = [v for key, v in data.items() if key.startswith(prefix)]
        if not pairs:
            continue
        x, y = map(sum, zip(*pairs))
        ratios = [t / u for t, u in pairs]
        print(prefix.rstrip("/") or "全部", len(pairs), f"达到{threshold}倍", sum(r >= threshold for r in ratios),
              f"中位 {statistics.median(ratios):.2f} 几何平均 {statistics.geometric_mean(ratios):.2f}",
              f"各执行一次 {x:,.2f} → {y:,.2f} ns 总耗时比 {x/y:.2f}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("size").add_argument("refs", nargs="+")
    bench = sub.add_parser("bench")
    bench.add_argument("files", nargs=2, type=Path)
    bench.add_argument("--count", type=int, default=7, help="每项应有的测量次数")
    bench.add_argument("--ranges", action="store_true", help="附每项最短和最长耗时")
    bench.add_argument("--full", action="store_true", help="要求基线的全部 223 项")
    args = parser.parse_args()
    if args.command == "size":
        for revision in args.refs:
            size(revision)
    else:
        try:
            compare(*args.files, count=args.count, ranges=args.ranges, full=args.full)
        except (OSError, ValueError) as error:
            parser.error(str(error))
