package charset

// UTF-8 的前缀规则允许样本在字符中途结束，也接受严格校验会拒绝的首字节 0xc0、0xc1 和 0xf5 至 0xf7。
var utf8Rules = prefixRules{name: "utf-8"}.compile([][]transition{
	0: {{0, 0x7f, 0, skip}, {0xc0, 0xdf, 1, skip}, {0xe0, 0xef, 2, skip}, {0xf0, 0xf7, 3, skip}},
	1: {{0x80, 0xbf, 0, skip}},
	2: {{0x80, 0xbf, 1, skip}},
	3: {{0x80, 0xbf, 2, skip}},
})

// UTF-16 的状态 0、1 表示码元内的位置，状态 2、3 在高代理项后检查配对。
var utf16BE = prefixRules{name: "utf-16be"}.compile([][]transition{
	0: {{0, 0xd7, 1, skip}, {0xd8, 0xdb, 2, skip}, {0xe0, 0xff, 1, skip}},
	1: {{0, 0xff, 0, skip}},
	2: {{0, 0xff, 3, skip}},
	3: {{0xdc, 0xdf, 1, skip}},
})

var utf16LE = prefixRules{name: "utf-16le"}.compile([][]transition{
	0: {{0, 0xff, 1, skip}},
	1: {{0, 0xd7, 0, skip}, {0xd8, 0xdb, 2, skip}, {0xe0, 0xff, 0, skip}},
	2: {{0, 0xff, 3, skip}},
	3: {{0xdc, 0xdf, 0, skip}},
})

var utf32BE = prefixRules{name: "utf-32be"}.compile([][]transition{
	0: {{0, 0, 1, skip}},
	1: {{0, 0x1f, 2, skip}},
	2: {{0, 0xff, 3, skip}},
	3: {{0, 0xff, 0, skip}},
})

var utf32LE = prefixRules{name: "utf-32le"}.compile([][]transition{
	0: {{0, 0xff, 1, skip}},
	1: {{0, 0xff, 2, skip}},
	2: {{0, 0x1f, 3, skip}},
	3: {{0, 0, 0, skip}},
})
