#!/usr/bin/env python3
"""离线统计 Git 中的 Go 和汇编源码，或复核两次核心基准的完整结果。"""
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
            if not entry.isfile() or not entry.name.endswith((".go", ".s")):
                continue
            data = files.extractfile(entry).read()
            if entry.name.endswith(".s"):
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


def read(path):
    """读取 Go 基准文本，拒绝缺少环境、结束标志或分配统计的文件。"""
    env, samples = {}, defaultdict(list)
    content = path.read_text(encoding="utf-8").splitlines()
    for line in content:
        key, _, value = line.partition(": ")
        if key in ("goos", "goarch", "pkg", "cpu"):
            env[key] = value.strip()
        if line.startswith("Benchmark"):
            fields = line.split()
            samples[fields[0][9:]].append(tuple(float(fields[fields.index(unit) - 1])
                                               for unit in ("ns/op", "B/op", "allocs/op")))
    if len(env) != 4 or "PASS" not in content or any(line.startswith("FAIL") for line in content):
        raise ValueError(f"基准未完整通过 {path}")
    return env, samples


def compare(before, after):
    """每项分别取中位数。总耗时比按每个操作执行一次计算。"""
    env, a = read(before)
    current, b = read(after)
    counts = {len(v) for v in [*a.values(), *b.values()]}
    if env != current or a.keys() != b.keys() or len(counts) != 1:
        raise ValueError("两边的运行环境、用例或样本次数不一致")
    print(*env.values(), "每项次数", counts.pop())
    print("| 用例 | 优化前 ns/op | 优化后 ns/op | 倍数 | B/op 前 → 后 | 分配次数前 → 后 |")
    print("| --- | ---: | ---: | ---: | ---: | ---: |")
    data = {}
    for key in a:
        (t, m, c), (u, n, d) = [list(map(statistics.median, zip(*v[key]))) for v in (a, b)]
        if not (min(t, u) > 0 and math.isfinite(t + u)):
            raise ValueError(f"基准时间异常 {key}")
        data[key] = (t, u)
        print(f"| {key} | {t:,.2f} | {u:,.2f} | {t/u:,.2f} | {m:,.0f} → {n:,.0f} | {c:g} → {d:g} |")
    for group in ("核心", "文本对照", "数组抽样/读取", "数组抽样/移除", ""):
        pairs = [v for key, v in data.items() if key.startswith(group)]
        if not pairs:
            continue
        x, y = map(sum, zip(*pairs))
        ratios = [t / u for t, u in pairs]
        print(group or "全部", len(pairs), "达到100倍", sum(r >= 100 for r in ratios),
              f"中位 {statistics.median(ratios):.2f} 几何平均 {statistics.geometric_mean(ratios):.2f}",
              f"各执行一次 {x:,.2f} → {y:,.2f} ns 总耗时比 {x/y:.2f}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("size").add_argument("refs", nargs="+")
    sub.add_parser("bench").add_argument("files", nargs=2, type=Path)
    args = parser.parse_args()
    if args.command == "size":
        for revision in args.refs:
            size(revision)
    else:
        compare(*args.files)
