// Package openai 通过 OpenAI Responses 接口翻译文本。
//
// 用 [NewOpenAI翻译] 设置提示词和密钥，再用 [OpenAI翻译.E使用模型] 选择模型。
// 模板中的 {目标语言} 和 {内容} 分别替换为语言编码和原文。发送前请确认数据权限和计费。
package openai
