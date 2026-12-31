# 字符编码检测与转换

`charset` 继承了 chardet 的字频和前缀规则，用于在来源编码未知时缩小候选范围。明确知道编码时可直接使用 `Codec`，或者使用 [encoding](../encoding) 提供的中文命令。

- `Mostlike` 优先检查字节顺序标记，再从 Unicode 和 HZ-GB2312 中选择，未命中才比较其他候选。评分相同取首次出现的候选。
- `Possible` 对全部可行候选按分数稳定排序。它与 `Mostlike` 使用的比较范围不同，首项未必一致。
- `NewReader` 只去掉开头的一个匹配标记。预读到完整标记后可以直接调用 `NewReader(r, Mostlike(head), head)`，此时输入流应接在预读区之后。建议预读至少四字节，区分 UTF-16LE 与 UTF-32LE。没有匹配标记时仍需传入常规键名。
- `NeWriter` 沿用历史拼写，支持写入标记。使用完毕后应通过 `io.Closer` 关闭以刷新缓冲区。未知编码返回 `ErrUnknown`，不会提前写入标记。

| 检测类别 | 常规名称 | 识别标记时的历史名称 |
| --- | --- | --- |
| Unicode | `utf-8`、`utf-16be`、`utf-16le`、`utf-32be`、`utf-32le` | `utf8`、`utf16-be`、`utf16-le`、`utf32-be`、`utf32-le` |
| 中文 | `hz-gb2312`、`gbk`、`gb18030`、`big5` | `gb18030` |
| 日文 | `euc-jp`、`shift-jis`、`iso-2022-jp` | 无 |
| 韩文 | `euc-kr` | 无 |

`Codec` 默认接受常规名称中的 UTF-8、UTF-16 和中日韩编码。带完整标记的 UTF-32 可通过历史名称读取。其他 UTF-32 输入和输出通过 `UTF32BE`、`UTF32LE` 的 `NewEncoder`、`NewDecoder` 使用。检测允许样本在字符中途结束，严格验证 UTF-8 可用标准库 `utf8.Valid`。

[可运行示例](字符编码示例_test.go)覆盖候选查询和读写。[属性测试](流式属性_test.go)覆盖分块、字节序、最低分候选、短写以及前缀状态转移。

代码来源与授权核实进度见[内嵌源码与许可](../docs/技术资料/内嵌源码与许可.md)。
