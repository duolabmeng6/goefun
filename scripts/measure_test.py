"""验证公开的基准记录和损坏样本是否能区分。"""
import io
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from tempfile import TemporaryDirectory

import measure


class BenchmarkData(unittest.TestCase):
    def test_history(self):
        folder = Path(__file__).resolve().parents[1] / "docs/技术资料/基准实测"
        avx2 = {folder / "AVX2优化前.txt", folder / "AVX2基线.txt"}
        with redirect_stdout(io.StringIO()):
            for path in sorted(set(folder.glob("*优化前.txt")) | avx2):
                with self.subTest(name=path.name):
                    if path in avx2:
                        measure.compare(path, folder / "AVX2优化后.txt", count=9)
                    else:
                        after = path.with_name(path.name.replace("前.txt", "后.txt"))
                        measure.compare(path, after, count=7)

    def test_full(self):
        root = Path(__file__).resolve().parents[1] / "docs/技术资料/基准实测"
        names = set(measure.ORDERS)
        for label in ("第四轮", "数组第一轮", "长文定位", "短词折叠", "相似文本",
                      "数值切片", "定长文本", "长文校验", "长片段"):
            names.update(measure.read(root / (label + "优化前.txt"))[1])
        self.assertEqual(len(names), 223)
        self.assertEqual(measure.suite(names), "all")
        names.remove("订单/整读")
        with self.assertRaises(ValueError):
            measure.suite(names)
        with self.assertRaises(ValueError):
            measure.suite(names | {"订单/未知"})

    def test_invalid(self):
        header = "goos: linux\ngoarch: amd64\npkg: core\ncpu: model\n"
        row = "Benchmark订单/{} 1 11 ns/op 10 B/op 1 allocs/op\n"
        batch = header + "".join(row.format(op) for op in ("字段", "整读", "逐行")) + "PASS\n"
        valid = batch * 2
        with TemporaryDirectory() as folder, redirect_stdout(io.StringIO()):
            a, b = (Path(folder) / p for p in ("a", "b"))
            a.write_text(valid, encoding="utf-8")
            b.write_text(valid, encoding="utf-8")
            measure.compare(a, b, count=2, ranges=True)
            with self.assertRaises(ValueError):
                measure.compare(a, b, count=2, full=True)
            pkg = "github.com/duolabmeng6/goefun"
            a.write_text(valid.replace("pkg: core", "pkg: " + pkg + "/v3/core"), encoding="utf-8")
            b.write_text(valid.replace("pkg: core", "pkg: " + pkg + "/v2/core"), encoding="utf-8")
            measure.compare(a, b, count=2)
            b.write_text(valid.replace("pkg: core", "pkg: " + pkg + "/v2/charset"), encoding="utf-8")
            with self.assertRaises(ValueError):
                measure.compare(a, b, count=2)
            a.write_text(valid, encoding="utf-8")
            for key, bad in (
                ("次数", batch),
                ("缺项", valid.replace(row.format("逐行"), "")),
                ("重复", valid.replace("字段", "整读")),
                ("无效值", valid.replace("11 ns", "nan ns", 1)),
                ("迭代数", valid.replace(" 1 11", " 0 11", 1)),
                ("失败", valid + "FAIL\n"),
                ("截断", valid[:-5]),
                ("平台变更", valid.replace("amd64", "arm64", 1)),
                ("空轮次", batch + header + "PASS\n"),
            ):
                with self.subTest(key=key):
                    b.write_text(bad, encoding="utf-8")
                    with self.assertRaises(ValueError):
                        measure.compare(b, b, count=2)
            b.write_text(valid.replace("linux", "darwin"), encoding="utf-8")
            with self.assertRaises(ValueError):
                measure.compare(a, b, count=2)


if __name__ == "__main__":
    unittest.main()
