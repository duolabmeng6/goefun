#!/usr/bin/env python3
"""让每个可执行 Go 示例在单独的进程和临时目录内运行，核对两份知识库。"""

import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def run_package(binary, report):
    pkg = Path.cwd().relative_to(ROOT)
    (report / pkg).mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as home:
        env = dict(PATH=os.environ["PATH"], HOME=home, TMPDIR=home, TZ="Asia/Shanghai",
                   LANG="C.UTF-8", GOMAXPROCS="2", GOPROXY="off", GOENV="off")
        names = subprocess.check_output([binary, "-test.list", "^Example"], env=env,
                                        cwd=home, text=True, timeout=30)
    for name in names.splitlines():
        if not name.startswith("Example"):
            continue
        with tempfile.TemporaryDirectory() as work:
            env.update(HOME=work, TMPDIR=work)
            result = subprocess.run([binary, "-test.v", "-test.timeout=30s", "-test.run", f"^{name}$"],
                                    cwd=work, env=env, stdout=subprocess.PIPE,
                                    stderr=subprocess.STDOUT, text=True, timeout=40)
            if result.returncode or f"--- PASS: {name} (" not in result.stdout:
                sys.exit(f"{pkg} {name} 失败\n{result.stdout}")
        (report / pkg / name).touch(exist_ok=False)


def check(report):
    expected = set()
    for title in ("函数知识库", "文件系统扩展知识库"):
        data = (ROOT / "docs/函数手册" / (title + ".json")).read_text(encoding="utf-8")
        for item in json.loads(data):
            for ex in item["示例"]:
                expected.add(Path(ex["源码"].split("#")[0]).parent / ex["名称"])
    runner = f'python3 "{Path(__file__).resolve()}" "{report}"'
    for module in (ROOT, ROOT / "v2/storage/fsdisk"):
        args = ["go", "test", "-mod=readonly", "-count=1", "-exec", runner, "-run", "^Example"]
        if module != ROOT:
            for name in ("go.mod", "go.sum"):
                shutil.copy(module / name, report)
            mod = f"-modfile={report}/go.mod"
            subprocess.run(["go", "mod", "edit", mod, f"-replace=github.com/duolabmeng6/goefun/v2={ROOT}"],
                           cwd=module, check=True)
            args.append(mod)
        subprocess.run([*args, "./..."], cwd=module, check=True)
    passed = {f.relative_to(report) for f in report.rglob("Example*") if f.is_file()}
    if missing := expected - passed:
        sys.exit("未执行的示例\n" + "\n".join(map(str, sorted(missing))))
    print(f"独立进程通过 {len(passed)} 个示例，覆盖两份知识库中的 {len(expected)} 个示例。")


if __name__ == "__main__":
    if len(sys.argv) == 1:
        with tempfile.TemporaryDirectory() as tmp:
            check(Path(tmp).resolve())
    else:
        run_package(sys.argv[2], Path(sys.argv[1]))
