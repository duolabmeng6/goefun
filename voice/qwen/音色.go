package qwen

import "github.com/duolabmeng6/goefun/v3/voice"

// Qwen TTS 系统音色 ID，保留服务要求的大小写和空格。
const (
	Cherry     = "Cherry"
	Serena     = "Serena"
	Ethan      = "Ethan"
	Chelsie    = "Chelsie"
	Momo       = "Momo"
	Vivian     = "Vivian"
	Moon       = "Moon"
	Maia       = "Maia"
	Kai        = "Kai"
	Nofish     = "Nofish"
	Bella      = "Bella"
	Jennifer   = "Jennifer"
	Ryan       = "Ryan"
	Katerina   = "Katerina"
	Aiden      = "Aiden"
	EldricSage = "Eldric Sage"
	Mia        = "Mia"
	Mochi      = "Mochi"
	Bellona    = "Bellona"
	Vincent    = "Vincent"
	Bunny      = "Bunny"
	Neil       = "Neil"
	Elias      = "Elias"
	Arthur     = "Arthur"
	Nini       = "Nini"
	Ebona      = "Ebona"
	Seren      = "Seren"
	Pip        = "Pip"
	Stella     = "Stella"
	Bodega     = "Bodega"
	Sonrisa    = "Sonrisa"
	Alek       = "Alek"
	Dolce      = "Dolce"
	Sohee      = "Sohee"
	OnoAnna    = "Ono Anna"
	Lenn       = "Lenn"
	Emilien    = "Emilien"
	Andre      = "Andre"
	RadioGol   = "Radio Gol"
	Jada       = "Jada"
	Dylan      = "Dylan"
	Li         = "Li"
	Marcus     = "Marcus"
	Roy        = "Roy"
	Peter      = "Peter"
	Sunny      = "Sunny"
	Eric       = "Eric"
	Rocky      = "Rocky"
	Kiki       = "Kiki"
)

// Voices 返回 Qwen TTS 系统音色的独立列表，供界面展示和按名称选择。
func Voices() []voice.Voice {
	return []voice.Voice{
		{ID: Cherry, Name: "芊悦", Note: "年轻女声，阳光自然"},
		{ID: Serena, Name: "Serena"},
		{ID: Ethan, Name: "晨煦", Note: "年轻男声，温暖有活力"},
		{ID: Chelsie, Name: "Chelsie"},
		{ID: Momo, Name: "Momo"},
		{ID: Vivian, Name: "Vivian"},
		{ID: Moon, Name: "Moon"},
		{ID: Maia, Name: "Maia"},
		{ID: Kai, Name: "Kai"},
		{ID: Nofish, Name: "不吃鱼"},
		{ID: Bella, Name: "Bella"},
		{ID: Jennifer, Name: "Jennifer"},
		{ID: Ryan, Name: "Ryan"},
		{ID: Katerina, Name: "Katerina"},
		{ID: Aiden, Name: "Aiden"},
		{ID: EldricSage, Name: "Eldric Sage"},
		{ID: Mia, Name: "Mia"},
		{ID: Mochi, Name: "Mochi"},
		{ID: Bellona, Name: "Bellona"},
		{ID: Vincent, Name: "Vincent"},
		{ID: Bunny, Name: "Bunny"},
		{ID: Neil, Name: "Neil"},
		{ID: Elias, Name: "Elias"},
		{ID: Arthur, Name: "Arthur"},
		{ID: Nini, Name: "Nini"},
		{ID: Ebona, Name: "Ebona"},
		{ID: Seren, Name: "Seren"},
		{ID: Pip, Name: "Pip"},
		{ID: Stella, Name: "Stella"},
		{ID: Bodega, Name: "Bodega"},
		{ID: Sonrisa, Name: "Sonrisa"},
		{ID: Alek, Name: "Alek"},
		{ID: Dolce, Name: "Dolce"},
		{ID: Sohee, Name: "Sohee"},
		{ID: OnoAnna, Name: "Ono Anna"},
		{ID: Lenn, Name: "Lenn"},
		{ID: Emilien, Name: "Emilien"},
		{ID: Andre, Name: "Andre"},
		{ID: RadioGol, Name: "Radio Gol"},
		{ID: Jada, Name: "Jada"},
		{ID: Dylan, Name: "Dylan"},
		{ID: Li, Name: "Li"},
		{ID: Marcus, Name: "Marcus"},
		{ID: Roy, Name: "Roy"},
		{ID: Peter, Name: "Peter"},
		{ID: Sunny, Name: "Sunny"},
		{ID: Eric, Name: "Eric"},
		{ID: Rocky, Name: "Rocky"},
		{ID: Kiki, Name: "Kiki"},
	}
}
