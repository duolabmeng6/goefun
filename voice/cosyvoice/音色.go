package cosyvoice

import "github.com/duolabmeng6/goefun/v2/voice"

// 系统音色与能力标记对照 duolabmeng6/voice_hub 0090709 的阿里云 CosyVoice 音色表。
const (
	Longanyang     = "longanyang"
	Longanhuan     = "longanhuan"
	LonghuhuV3     = "longhuhu_v3"
	LongpaopaoV3   = "longpaopao_v3"
	LongjielidouV3 = "longjielidou_v3"
	LongxianV3     = "longxian_v3"
	LonglingV3     = "longling_v3"
	LongshanshanV3 = "longshanshan_v3"
	LongniuniuV3   = "longniuniu_v3"
	LongjiaxinV3   = "longjiaxin_v3"
	LongjiayiV3    = "longjiayi_v3"
	LonganyueV3    = "longanyue_v3"
	LonglaotieV3   = "longlaotie_v3"
	LongshangeV3   = "longshange_v3"
	LonganminV3    = "longanmin_v3"
	LoongkyongV3   = "loongkyong_v3"
	LoongrikoV3    = "loongriko_v3"
	LoongtomokaV3  = "loongtomoka_v3"
	LoongabbyV3    = "loongabby_v3"
	LoongandyV3    = "loongandy_v3"
	LoongannieV3   = "loongannie_v3"
	LoongavaV3     = "loongava_v3"
	LoongbethV3    = "loongbeth_v3"
	LoongbettyV3   = "loongbetty_v3"
	LoongcallyV3   = "loongcally_v3"
	LoongcindyV3   = "loongcindy_v3"
	LoongdavidV3   = "loongdavid_v3"
	LoongdonnaV3   = "loongdonna_v3"
	LoongemilyV3   = "loongemily_v3"
	LoongericV3    = "loongeric_v3"
	LoonglunaV3    = "loongluna_v3"
	LoonglucaV3    = "loongluca_v3"
	LoongtomoyaV3  = "loongtomoya_v3"
	LoongyuunaV3   = "loongyuuna_v3"
	LoongyuumaV3   = "loongyuuma_v3"
	LoongjihunV3   = "loongjihun_v3"
	LoongindahV3   = "loongindah_v3"
	LongfeiV3      = "longfei_v3"
	LongyingxiaoV3 = "longyingxiao_v3"
	LongyingxunV3  = "longyingxun_v3"
	LongyingjingV3 = "longyingjing_v3"
	LongyinglingV3 = "longyingling_v3"
	LongyingtaoV3  = "longyingtao_v3"
	LongxiaochunV3 = "longxiaochun_v3"
	LongxiaoxiaV3  = "longxiaoxia_v3"
	LongyumiV3     = "longyumi_v3"
	LonganyunV3    = "longanyun_v3"
	LonganwenV3    = "longanwen_v3"
	LonganliV3     = "longanli_v3"
	LonganlangV3   = "longanlang_v3"
	LongyingmuV3   = "longyingmu_v3"
	LongantaiV3    = "longantai_v3"
	LonghuaV3      = "longhua_v3"
	LongchengV3    = "longcheng_v3"
	LongzeV3       = "longze_v3"
	LongzheV3      = "longzhe_v3"
	LongyanV3      = "longyan_v3"
	LongxingV3     = "longxing_v3"
	LongtianV3     = "longtian_v3"
	LongwanV3      = "longwan_v3"
	LongqiangV3    = "longqiang_v3"
	LongfeifeiV3   = "longfeifei_v3"
	LonghaoV3      = "longhao_v3"
	LonganrouV3    = "longanrou_v3"
	LonghanV3      = "longhan_v3"
	LonganzhiV3    = "longanzhi_v3"
	LonganlingV3   = "longanling_v3"
	LonganyaV3     = "longanya_v3"
	LonganqinV3    = "longanqin_v3"
	LongmiaoV3     = "longmiao_v3"
	LongsanshuV3   = "longsanshu_v3"
	LongyuanV3     = "longyuan_v3"
	LongyueV3      = "longyue_v3"
	LongxiuV3      = "longxiu_v3"
	LongnanV3      = "longnan_v3"
	LongwanjunV3   = "longwanjun_v3"
	LongyichenV3   = "longyichen_v3"
	LonglaoboV3    = "longlaobo_v3"
	LonglaoyiV3    = "longlaoyi_v3"
	LongjiqiV3     = "longjiqi_v3"
	LonghougeV3    = "longhouge_v3"
	LongdaiyuV3    = "longdaiyu_v3"
	LonganranV3    = "longanran_v3"
	LonganxuanV3   = "longanxuan_v3"
	LongshuoV3     = "longshuo_v3"
	LongshuV3      = "longshu_v3"
	LoongbellaV3   = "loongbella_v3"
)

// Spec 记录系统音色支持的模型、标记语言、指令和时间戳。复刻音色由用户自行管理。
type Spec struct {
	voice.Voice
	Model                                                string
	SupportsSSML, SupportsInstruction, SupportsTimestamp bool
}

// Voices 按音色表顺序返回系统音色和能力副本，修改结果不影响后续调用。
func Voices() []Spec { return append([]Spec(nil), catalog[:]...) }

// LookupVoice 按区分大小写的音色 ID 查找系统音色。未收录的音色返回 false。
func LookupVoice(id string) (Spec, bool) {
	for i := range catalog {
		if catalog[i].ID == id {
			return catalog[i], true
		}
	}
	return Spec{}, false
}

var catalog = [...]Spec{
	{voice.Voice{ID: Longanyang, Name: "龙安洋", Language: "中文（普通话）、英文", Note: "阳光大男孩"}, Model, true, true, true},
	{voice.Voice{ID: Longanhuan, Name: "龙安欢", Language: "中文（普通话）、英文", Note: "欢脱元气女"}, Model, true, true, true},
	{voice.Voice{ID: LonghuhuV3, Name: "龙呼呼", Language: "中文（普通话）、英文", Note: "天真烂漫女童"}, Model, true, true, true},
	{voice.Voice{ID: LongpaopaoV3, Name: "龙泡泡", Language: "中文（普通话）、英文", Note: "飞天泡泡音"}, Model, true, false, true},
	{voice.Voice{ID: LongjielidouV3, Name: "龙杰力豆", Language: "中文（普通话）、英文", Note: "阳光顽皮男"}, Model, true, false, true},
	{voice.Voice{ID: LongxianV3, Name: "龙仙", Language: "中文（普通话）、英文", Note: "豪放可爱女"}, Model, true, false, true},
	{voice.Voice{ID: LonglingV3, Name: "龙铃", Language: "中文（普通话）、英文", Note: "稚气呆板女"}, Model, true, false, true},
	{voice.Voice{ID: LongshanshanV3, Name: "龙闪闪", Language: "中文（普通话）、英文", Note: "戏剧化童声"}, Model, true, false, true},
	{voice.Voice{ID: LongniuniuV3, Name: "龙牛牛", Language: "中文（普通话）、英文", Note: "阳光男童声"}, Model, true, false, true},
	{voice.Voice{ID: LongjiaxinV3, Name: "龙嘉欣", Language: "中文（粤语）、英文", Note: "优雅粤语女"}, Model, true, false, true},
	{voice.Voice{ID: LongjiayiV3, Name: "龙嘉怡", Language: "中文（粤语）、英文", Note: "知性粤语女"}, Model, true, false, true},
	{voice.Voice{ID: LonganyueV3, Name: "龙安粤", Language: "中文（粤语）、英文", Note: "欢脱粤语男"}, Model, true, false, true},
	{voice.Voice{ID: LonglaotieV3, Name: "龙老铁", Language: "中文（东北话）、英文", Note: "东北直率男"}, Model, true, false, true},
	{voice.Voice{ID: LongshangeV3, Name: "龙陕哥", Language: "中文（陕西话）、英文", Note: "原味陕北男"}, Model, true, false, true},
	{voice.Voice{ID: LonganminV3, Name: "龙安闽", Language: "中文（闽南话）、英文", Note: "清纯萝莉女"}, Model, true, false, true},
	{voice.Voice{ID: LoongkyongV3, Name: "loongkyong", Language: "韩语", Note: "韩语女"}, Model, false, false, false},
	{voice.Voice{ID: LoongrikoV3, Name: "Riko", Language: "日语", Note: "二次元霓虹女"}, Model, false, false, false},
	{voice.Voice{ID: LoongtomokaV3, Name: "loongtomoka", Language: "日语", Note: "日语女"}, Model, false, false, false},
	{voice.Voice{ID: LoongabbyV3, Name: "loongabby", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongandyV3, Name: "loongandy", Language: "美式英语", Note: "美式英文男"}, Model, false, false, false},
	{voice.Voice{ID: LoongannieV3, Name: "loongannie", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongavaV3, Name: "loongava", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongbethV3, Name: "loongbeth", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongbettyV3, Name: "loongbetty", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongcallyV3, Name: "loongcally", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongcindyV3, Name: "loongcindy", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongdavidV3, Name: "loongdavid", Language: "美式英语", Note: "美式英文男"}, Model, false, false, false},
	{voice.Voice{ID: LoongdonnaV3, Name: "loongdonna", Language: "美式英语", Note: "美式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongemilyV3, Name: "loongemily", Language: "英式英语", Note: "英式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoongericV3, Name: "loongeric", Language: "英式英语", Note: "英式英文男"}, Model, false, false, false},
	{voice.Voice{ID: LoonglunaV3, Name: "loongluna", Language: "英式英语", Note: "英式英文女"}, Model, false, false, false},
	{voice.Voice{ID: LoonglucaV3, Name: "loongluca", Language: "英式英语", Note: "英式英文男"}, Model, false, false, false},
	{voice.Voice{ID: LoongtomoyaV3, Name: "loongtomoya", Language: "日语", Note: "日语男"}, Model, false, false, false},
	{voice.Voice{ID: LoongyuunaV3, Name: "Yuuna", Language: "日语", Note: "日语女"}, Model, false, false, false},
	{voice.Voice{ID: LoongyuumaV3, Name: "Yuuma", Language: "日语", Note: "日语男"}, Model, false, false, false},
	{voice.Voice{ID: LoongjihunV3, Name: "Jihun", Language: "韩语", Note: "韩语男"}, Model, false, false, false},
	{voice.Voice{ID: LoongindahV3, Name: "loongindah", Language: "印尼语", Note: "印尼女"}, Model, false, false, false},
	{voice.Voice{ID: LongfeiV3, Name: "龙飞", Language: "中文（普通话）、英文", Note: "热血磁性男"}, Model, true, false, true},
	{voice.Voice{ID: LongyingxiaoV3, Name: "龙应笑", Language: "中文（普通话）、英文", Note: "清甜推销女"}, Model, true, false, true},
	{voice.Voice{ID: LongyingxunV3, Name: "龙应询", Language: "中文（普通话）、英文", Note: "年轻青涩男"}, Model, true, false, true},
	{voice.Voice{ID: LongyingjingV3, Name: "龙应静", Language: "中文（普通话）、英文", Note: "低调冷静女"}, Model, true, false, true},
	{voice.Voice{ID: LongyinglingV3, Name: "龙应聆", Language: "中文（普通话）、英文", Note: "温和共情女"}, Model, true, false, true},
	{voice.Voice{ID: LongyingtaoV3, Name: "龙应桃", Language: "中文（普通话）、英文", Note: "温柔淡定女"}, Model, true, false, true},
	{voice.Voice{ID: LongxiaochunV3, Name: "龙小淳", Language: "中文（普通话）、英文", Note: "知性积极女"}, Model, true, false, true},
	{voice.Voice{ID: LongxiaoxiaV3, Name: "龙小夏", Language: "中文（普通话）、英文", Note: "沉稳权威女"}, Model, true, false, true},
	{voice.Voice{ID: LongyumiV3, Name: "YUMI", Language: "中文（普通话）、英文", Note: "正经青年女"}, Model, true, false, true},
	{voice.Voice{ID: LonganyunV3, Name: "龙安昀", Language: "中文（普通话）、英文", Note: "居家暖男"}, Model, true, false, true},
	{voice.Voice{ID: LonganwenV3, Name: "龙安温", Language: "中文（普通话）、英文", Note: "优雅知性女"}, Model, true, false, true},
	{voice.Voice{ID: LonganliV3, Name: "龙安莉", Language: "中文（普通话）、英文", Note: "利落从容女"}, Model, true, false, true},
	{voice.Voice{ID: LonganlangV3, Name: "龙安朗", Language: "中文（普通话）、英文", Note: "清爽利落男"}, Model, true, false, true},
	{voice.Voice{ID: LongyingmuV3, Name: "龙应沐", Language: "中文（普通话）、英文", Note: "优雅知性女"}, Model, true, false, true},
	{voice.Voice{ID: LongantaiV3, Name: "龙安台", Language: "中文（普通话）、英文", Note: "嗲甜台湾女"}, Model, true, false, true},
	{voice.Voice{ID: LonghuaV3, Name: "龙华", Language: "中文（普通话）、英文", Note: "元气甜美女"}, Model, true, false, true},
	{voice.Voice{ID: LongchengV3, Name: "龙橙", Language: "中文（普通话）、英文", Note: "智慧青年男"}, Model, true, false, true},
	{voice.Voice{ID: LongzeV3, Name: "龙泽", Language: "中文（普通话）、英文", Note: "温暖元气男"}, Model, true, false, true},
	{voice.Voice{ID: LongzheV3, Name: "龙哲", Language: "中文（普通话）、英文", Note: "呆板大暖男"}, Model, true, false, true},
	{voice.Voice{ID: LongyanV3, Name: "龙颜", Language: "中文（普通话）、英文", Note: "温暖春风女"}, Model, true, false, true},
	{voice.Voice{ID: LongxingV3, Name: "龙星", Language: "中文（普通话）、英文", Note: "温婉邻家女"}, Model, true, false, true},
	{voice.Voice{ID: LongtianV3, Name: "龙天", Language: "中文（普通话）、英文", Note: "磁性理智男"}, Model, true, false, true},
	{voice.Voice{ID: LongwanV3, Name: "龙婉", Language: "中文（普通话）、英文", Note: "细腻柔声女"}, Model, true, false, true},
	{voice.Voice{ID: LongqiangV3, Name: "龙嫱", Language: "中文（普通话）、英文", Note: "浪漫风情女"}, Model, true, false, true},
	{voice.Voice{ID: LongfeifeiV3, Name: "龙菲菲", Language: "中文（普通话）、英文", Note: "甜美娇气女"}, Model, true, false, true},
	{voice.Voice{ID: LonghaoV3, Name: "龙浩", Language: "中文（普通话）、英文", Note: "多情忧郁男"}, Model, true, false, true},
	{voice.Voice{ID: LonganrouV3, Name: "龙安柔", Language: "中文（普通话）、英文", Note: "温柔闺蜜女"}, Model, true, false, true},
	{voice.Voice{ID: LonghanV3, Name: "龙寒", Language: "中文（普通话）、英文", Note: "温暖痴情男"}, Model, true, false, true},
	{voice.Voice{ID: LonganzhiV3, Name: "龙安智", Language: "中文（普通话）、英文", Note: "睿智轻熟男"}, Model, true, false, true},
	{voice.Voice{ID: LonganlingV3, Name: "龙安灵", Language: "中文（普通话）、英文", Note: "思维灵动女"}, Model, true, false, true},
	{voice.Voice{ID: LonganyaV3, Name: "龙安雅", Language: "中文（普通话）、英文", Note: "高雅气质女"}, Model, true, false, true},
	{voice.Voice{ID: LonganqinV3, Name: "龙安亲", Language: "中文（普通话）、英文", Note: "亲和活泼女"}, Model, true, false, true},
	{voice.Voice{ID: LongmiaoV3, Name: "龙妙", Language: "中文（普通话）、英文", Note: "抑扬顿挫女"}, Model, true, false, true},
	{voice.Voice{ID: LongsanshuV3, Name: "龙三叔", Language: "中文（普通话）、英文", Note: "沉稳质感男"}, Model, true, false, true},
	{voice.Voice{ID: LongyuanV3, Name: "龙媛", Language: "中文（普通话）、英文", Note: "温暖治愈女"}, Model, true, false, true},
	{voice.Voice{ID: LongyueV3, Name: "龙悦", Language: "中文（普通话）、英文", Note: "温暖磁性女"}, Model, true, false, true},
	{voice.Voice{ID: LongxiuV3, Name: "龙修", Language: "中文（普通话）、英文", Note: "博才说书男"}, Model, true, false, true},
	{voice.Voice{ID: LongnanV3, Name: "龙楠", Language: "中文（普通话）、英文", Note: "睿智青年男"}, Model, true, false, true},
	{voice.Voice{ID: LongwanjunV3, Name: "龙婉君", Language: "中文（普通话）、英文", Note: "细腻柔声女"}, Model, true, false, true},
	{voice.Voice{ID: LongyichenV3, Name: "龙逸尘", Language: "中文（普通话）、英文", Note: "洒脱活力男"}, Model, true, false, true},
	{voice.Voice{ID: LonglaoboV3, Name: "龙老伯", Language: "中文（普通话）、英文", Note: "沧桑岁月爷"}, Model, true, false, true},
	{voice.Voice{ID: LonglaoyiV3, Name: "龙老姨", Language: "中文（普通话）、英文", Note: "烟火从容阿姨"}, Model, true, false, true},
	{voice.Voice{ID: LongjiqiV3, Name: "龙机器", Language: "中文（普通话）、英文", Note: "呆萌机器人"}, Model, true, false, true},
	{voice.Voice{ID: LonghougeV3, Name: "龙猴哥", Language: "中文（普通话）、英文", Note: "经典猴哥"}, Model, true, false, true},
	{voice.Voice{ID: LongdaiyuV3, Name: "龙黛玉", Language: "中文（普通话）、英文", Note: "娇率才女音"}, Model, true, false, true},
	{voice.Voice{ID: LonganranV3, Name: "龙安燃", Language: "中文（普通话）、英文", Note: "活泼质感女"}, Model, true, false, true},
	{voice.Voice{ID: LonganxuanV3, Name: "龙安宣", Language: "中文（普通话）、英文", Note: "经典直播女"}, Model, true, false, true},
	{voice.Voice{ID: LongshuoV3, Name: "龙硕", Language: "中文（普通话）、英文", Note: "博才干练男"}, Model, true, false, true},
	{voice.Voice{ID: LongshuV3, Name: "龙书", Language: "中文（普通话）、英文", Note: "沉稳青年男"}, Model, true, false, true},
	{voice.Voice{ID: LoongbellaV3, Name: "Bella3.0", Language: "中文（普通话）、英文", Note: "精准干练女"}, Model, true, false, true},
}
