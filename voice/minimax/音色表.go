package minimax

// MiniMax 系统音色 ID，顺序与 voice_hub 0.2.0 的系统音色表一致。
// 对照来源 https://github.com/duolabmeng6/voice_hub/blob/0090709275d017b571ca9886509d0db41d1dcab3/voice_hub/providers/minimax/voices.py
const (

	// 中文 (普通话)。
	MaleQnQingse                        = "male-qn-qingse"
	MaleQnJingying                      = "male-qn-jingying"
	MaleQnBadao                         = "male-qn-badao"
	MaleQnDaxuesheng                    = "male-qn-daxuesheng"
	FemaleShaonv                        = "female-shaonv"
	FemaleYujie                         = "female-yujie"
	FemaleChengshu                      = "female-chengshu"
	FemaleTianmei                       = "female-tianmei"
	MaleQnQingseJingpin                 = "male-qn-qingse-jingpin"
	MaleQnJingyingJingpin               = "male-qn-jingying-jingpin"
	MaleQnBadaoJingpin                  = "male-qn-badao-jingpin"
	MaleQnDaxueshengJingpin             = "male-qn-daxuesheng-jingpin"
	FemaleShaonvJingpin                 = "female-shaonv-jingpin"
	FemaleYujieJingpin                  = "female-yujie-jingpin"
	FemaleChengshuJingpin               = "female-chengshu-jingpin"
	FemaleTianmeiJingpin                = "female-tianmei-jingpin"
	CleverBoy                           = "clever_boy"
	CuteBoy                             = "cute_boy"
	LovelyGirl                          = "lovely_girl"
	CartoonPig                          = "cartoon_pig"
	BingjiaoDidi                        = "bingjiao_didi"
	JunlangNanyou                       = "junlang_nanyou"
	ChunzhenXuedi                       = "chunzhen_xuedi"
	LengdanXiongzhang                   = "lengdan_xiongzhang"
	BadaoShaoye                         = "badao_shaoye"
	TianxinXiaoling                     = "tianxin_xiaoling"
	QiaopiMengmei                       = "qiaopi_mengmei"
	WumeiYujie                          = "wumei_yujie"
	DiadiaXuemei                        = "diadia_xuemei"
	DanyaXuejie                         = "danya_xuejie"
	ChineseMandarinReliableExecutive    = "Chinese (Mandarin)_Reliable_Executive"
	ChineseMandarinNewsAnchor           = "Chinese (Mandarin)_News_Anchor"
	ChineseMandarinMatureWoman          = "Chinese (Mandarin)_Mature_Woman"
	ChineseMandarinUnrestrainedYoungMan = "Chinese (Mandarin)_Unrestrained_Young_Man"
	ArrogantMiss                        = "Arrogant_Miss"
	RobotArmor                          = "Robot_Armor"
	ChineseMandarinKindHeartedAntie     = "Chinese (Mandarin)_Kind-hearted_Antie"
	ChineseMandarinHkFlightAttendant    = "Chinese (Mandarin)_HK_Flight_Attendant"
	ChineseMandarinHumorousElder        = "Chinese (Mandarin)_Humorous_Elder"
	ChineseMandarinGentleman            = "Chinese (Mandarin)_Gentleman"
	ChineseMandarinWarmBestie           = "Chinese (Mandarin)_Warm_Bestie"
	ChineseMandarinMaleAnnouncer        = "Chinese (Mandarin)_Male_Announcer"
	ChineseMandarinSweetLady            = "Chinese (Mandarin)_Sweet_Lady"
	ChineseMandarinSouthernYoungMan     = "Chinese (Mandarin)_Southern_Young_Man"
	ChineseMandarinWiseWomen            = "Chinese (Mandarin)_Wise_Women"
	ChineseMandarinGentleYouth          = "Chinese (Mandarin)_Gentle_Youth"
	ChineseMandarinWarmGirl             = "Chinese (Mandarin)_Warm_Girl"
	ChineseMandarinKindHeartedElder     = "Chinese (Mandarin)_Kind-hearted_Elder"
	ChineseMandarinCuteSpirit           = "Chinese (Mandarin)_Cute_Spirit"
	ChineseMandarinRadioHost            = "Chinese (Mandarin)_Radio_Host"
	ChineseMandarinLyricalVoice         = "Chinese (Mandarin)_Lyrical_Voice"
	ChineseMandarinStraightforwardBoy   = "Chinese (Mandarin)_Straightforward_Boy"
	ChineseMandarinSincereAdult         = "Chinese (Mandarin)_Sincere_Adult"
	ChineseMandarinGentleSenior         = "Chinese (Mandarin)_Gentle_Senior"
	ChineseMandarinStubbornFriend       = "Chinese (Mandarin)_Stubborn_Friend"
	ChineseMandarinCrispGirl            = "Chinese (Mandarin)_Crisp_Girl"
	ChineseMandarinPureHeartedBoy       = "Chinese (Mandarin)_Pure-hearted_Boy"
	ChineseMandarinSoftGirl             = "Chinese (Mandarin)_Soft_Girl"

	// 中文 (粤语)。
	CantoneseProfessionalhostF = "Cantonese_ProfessionalHost（F)"
	CantoneseGentlelady        = "Cantonese_GentleLady"
	CantoneseProfessionalhostM = "Cantonese_ProfessionalHost（M)"
	CantonesePlayfulman        = "Cantonese_PlayfulMan"
	CantoneseCutegirl          = "Cantonese_CuteGirl"
	CantoneseKindwoman         = "Cantonese_KindWoman"

	// 英文。
	SantaClaus             = "Santa_Claus "
	Grinch                 = "Grinch"
	Rudolph                = "Rudolph"
	Arnold                 = "Arnold"
	CharmingSanta          = "Charming_Santa"
	CharmingLady           = "Charming_Lady"
	SweetGirl              = "Sweet_Girl"
	CuteElf                = "Cute_Elf"
	AttractiveGirl         = "Attractive_Girl"
	SereneWoman            = "Serene_Woman"
	EnglishTrustworthyMan  = "English_Trustworthy_Man"
	EnglishGracefulLady    = "English_Graceful_Lady"
	EnglishAussieBloke     = "English_Aussie_Bloke"
	EnglishWhisperingGirl  = "English_Whispering_girl"
	EnglishDiligentMan     = "English_Diligent_Man"
	EnglishGentleVoicedMan = "English_Gentle-voiced_man"

	// 日文。
	JapaneseIntellectualsenior   = "Japanese_IntellectualSenior"
	JapaneseDecisiveprincess     = "Japanese_DecisivePrincess"
	JapaneseLoyalknight          = "Japanese_LoyalKnight"
	JapaneseDominantman          = "Japanese_DominantMan"
	JapaneseSeriouscommander     = "Japanese_SeriousCommander"
	JapaneseColdqueen            = "Japanese_ColdQueen"
	JapaneseDependablewoman      = "Japanese_DependableWoman"
	JapaneseGentlebutler         = "Japanese_GentleButler"
	JapaneseKindlady             = "Japanese_KindLady"
	JapaneseCalmlady             = "Japanese_CalmLady"
	JapaneseOptimisticyouth      = "Japanese_OptimisticYouth"
	JapaneseGenerousizakayaowner = "Japanese_GenerousIzakayaOwner"
	JapaneseSportystudent        = "Japanese_SportyStudent"
	JapaneseInnocentboy          = "Japanese_InnocentBoy"
	JapaneseGracefulmaiden       = "Japanese_GracefulMaiden"

	// 韩文。
	KoreanSweetgirl            = "Korean_SweetGirl"
	KoreanCheerfulboyfriend    = "Korean_CheerfulBoyfriend"
	KoreanEnchantingsister     = "Korean_EnchantingSister"
	KoreanShygirl              = "Korean_ShyGirl"
	KoreanReliablesister       = "Korean_ReliableSister"
	KoreanStrictboss           = "Korean_StrictBoss"
	KoreanSassygirl            = "Korean_SassyGirl"
	KoreanChildhoodfriendgirl  = "Korean_ChildhoodFriendGirl"
	KoreanPlayboycharmer       = "Korean_PlayboyCharmer"
	KoreanElegantprincess      = "Korean_ElegantPrincess"
	KoreanBravefemalewarrior   = "Korean_BraveFemaleWarrior"
	KoreanBraveyouth           = "Korean_BraveYouth"
	KoreanCalmlady             = "Korean_CalmLady"
	KoreanEnthusiasticteen     = "Korean_EnthusiasticTeen"
	KoreanSoothinglady         = "Korean_SoothingLady"
	KoreanIntellectualsenior   = "Korean_IntellectualSenior"
	KoreanLonelywarrior        = "Korean_LonelyWarrior"
	KoreanMaturelady           = "Korean_MatureLady"
	KoreanInnocentboy          = "Korean_InnocentBoy"
	KoreanCharmingsister       = "Korean_CharmingSister"
	KoreanAthleticstudent      = "Korean_AthleticStudent"
	KoreanBraveadventurer      = "Korean_BraveAdventurer"
	KoreanCalmgentleman        = "Korean_CalmGentleman"
	KoreanWiseelf              = "Korean_WiseElf"
	KoreanCheerfulcooljunior   = "Korean_CheerfulCoolJunior"
	KoreanDecisivequeen        = "Korean_DecisiveQueen"
	KoreanColdyoungman         = "Korean_ColdYoungMan"
	KoreanMysteriousgirl       = "Korean_MysteriousGirl"
	KoreanQuirkygirl           = "Korean_QuirkyGirl"
	KoreanConsideratesenior    = "Korean_ConsiderateSenior"
	KoreanCheerfullittlesister = "Korean_CheerfulLittleSister"
	KoreanDominantman          = "Korean_DominantMan"
	KoreanAirheadedgirl        = "Korean_AirheadedGirl"
	KoreanReliableyouth        = "Korean_ReliableYouth"
	KoreanFriendlybigsister    = "Korean_FriendlyBigSister"
	KoreanGentleboss           = "Korean_GentleBoss"
	KoreanColdgirl             = "Korean_ColdGirl"
	KoreanHaughtylady          = "Korean_HaughtyLady"
	KoreanCharmingeldersister  = "Korean_CharmingElderSister"
	KoreanIntellectualman      = "Korean_IntellectualMan"
	KoreanCaringwoman          = "Korean_CaringWoman"
	KoreanWiseteacher          = "Korean_WiseTeacher"
	KoreanConfidentboss        = "Korean_ConfidentBoss"
	KoreanAthleticgirl         = "Korean_AthleticGirl"
	KoreanPossessiveman        = "Korean_PossessiveMan"
	KoreanGentlewoman          = "Korean_GentleWoman"
	KoreanCockyguy             = "Korean_CockyGuy"
	KoreanThoughtfulwoman      = "Korean_ThoughtfulWoman"
	KoreanOptimisticyouth      = "Korean_OptimisticYouth"

	// 西班牙文。
	SpanishSerenewoman            = "Spanish_SereneWoman"
	SpanishMaturepartner          = "Spanish_MaturePartner"
	SpanishCaptivatingstoryteller = "Spanish_CaptivatingStoryteller"
	SpanishNarrator               = "Spanish_Narrator"
	SpanishWisescholar            = "Spanish_WiseScholar"
	SpanishKindHeartedgirl        = "Spanish_Kind-heartedGirl"
	SpanishDeterminedmanager      = "Spanish_DeterminedManager"
	SpanishBossyleader            = "Spanish_BossyLeader"
	SpanishReservedyoungman       = "Spanish_ReservedYoungMan"
	SpanishConfidentwoman         = "Spanish_ConfidentWoman"
	SpanishThoughtfulman          = "Spanish_ThoughtfulMan"
	SpanishStrongWilledboy        = "Spanish_Strong-WilledBoy"
	SpanishSophisticatedlady      = "Spanish_SophisticatedLady"
	SpanishRationalman            = "Spanish_RationalMan"
	SpanishAnimecharacter         = "Spanish_AnimeCharacter"
	SpanishDeepTonedman           = "Spanish_Deep-tonedMan"
	SpanishFussyhostess           = "Spanish_Fussyhostess"
	SpanishSincereteen            = "Spanish_SincereTeen"
	SpanishFranklady              = "Spanish_FrankLady"
	SpanishComedian               = "Spanish_Comedian"
	SpanishDebator                = "Spanish_Debator"
	SpanishToughboss              = "Spanish_ToughBoss"
	SpanishWiselady               = "Spanish_Wiselady"
	SpanishSteadymentor           = "Spanish_Steadymentor"
	SpanishJovialman              = "Spanish_Jovialman"
	SpanishSantaclaus             = "Spanish_SantaClaus"
	SpanishRudolph                = "Spanish_Rudolph"
	SpanishIntonategirl           = "Spanish_Intonategirl"
	SpanishArnold                 = "Spanish_Arnold"
	SpanishGhost                  = "Spanish_Ghost"
	SpanishHumorouselder          = "Spanish_HumorousElder"
	SpanishEnergeticboy           = "Spanish_EnergeticBoy"
	SpanishWhimsicalgirl          = "Spanish_WhimsicalGirl"
	SpanishStrictboss             = "Spanish_StrictBoss"
	SpanishReliableman            = "Spanish_ReliableMan"
	SpanishSereneelder            = "Spanish_SereneElder"
	SpanishAngryman               = "Spanish_AngryMan"
	SpanishAssertivequeen         = "Spanish_AssertiveQueen"
	SpanishCaringgirlfriend       = "Spanish_CaringGirlfriend"
	SpanishPowerfulsoldier        = "Spanish_PowerfulSoldier"
	SpanishPassionatewarrior      = "Spanish_PassionateWarrior"
	SpanishChattygirl             = "Spanish_ChattyGirl"
	SpanishRomantichusband        = "Spanish_RomanticHusband"
	SpanishCompellinggirl         = "Spanish_CompellingGirl"
	SpanishPowerfulveteran        = "Spanish_PowerfulVeteran"
	SpanishSensiblemanager        = "Spanish_SensibleManager"
	SpanishThoughtfullady         = "Spanish_ThoughtfulLady"

	// 葡萄牙文。
	PortugueseSentimentallady         = "Portuguese_SentimentalLady"
	PortugueseBossyleader             = "Portuguese_BossyLeader"
	PortugueseWiselady                = "Portuguese_Wiselady"
	PortugueseStrongWilledboy         = "Portuguese_Strong-WilledBoy"
	PortugueseDeepVoicedgentleman     = "Portuguese_Deep-VoicedGentleman"
	PortugueseUpsetgirl               = "Portuguese_UpsetGirl"
	PortuguesePassionatewarrior       = "Portuguese_PassionateWarrior"
	PortugueseAnimecharacter          = "Portuguese_AnimeCharacter"
	PortugueseConfidentwoman          = "Portuguese_ConfidentWoman"
	PortugueseAngryman                = "Portuguese_AngryMan"
	PortugueseCaptivatingstoryteller  = "Portuguese_CaptivatingStoryteller"
	PortugueseGodfather               = "Portuguese_Godfather"
	PortugueseReservedyoungman        = "Portuguese_ReservedYoungMan"
	PortugueseSmartyounggirl          = "Portuguese_SmartYoungGirl"
	PortugueseKindHeartedgirl         = "Portuguese_Kind-heartedGirl"
	PortuguesePompouslady             = "Portuguese_Pompouslady"
	PortugueseGrinch                  = "Portuguese_Grinch"
	PortugueseDebator                 = "Portuguese_Debator"
	PortugueseSweetgirl               = "Portuguese_SweetGirl"
	PortugueseAttractivegirl          = "Portuguese_AttractiveGirl"
	PortugueseThoughtfulman           = "Portuguese_ThoughtfulMan"
	PortuguesePlayfulgirl             = "Portuguese_PlayfulGirl"
	PortugueseGorgeouslady            = "Portuguese_GorgeousLady"
	PortugueseLovelylady              = "Portuguese_LovelyLady"
	PortugueseSerenewoman             = "Portuguese_SereneWoman"
	PortugueseSadteen                 = "Portuguese_SadTeen"
	PortugueseMaturepartner           = "Portuguese_MaturePartner"
	PortugueseComedian                = "Portuguese_Comedian"
	PortugueseNaughtyschoolgirl       = "Portuguese_NaughtySchoolgirl"
	PortugueseNarrator                = "Portuguese_Narrator"
	PortugueseToughboss               = "Portuguese_ToughBoss"
	PortugueseFussyhostess            = "Portuguese_Fussyhostess"
	PortugueseDramatist               = "Portuguese_Dramatist"
	PortugueseSteadymentor            = "Portuguese_Steadymentor"
	PortugueseJovialman               = "Portuguese_Jovialman"
	PortugueseCharmingqueen           = "Portuguese_CharmingQueen"
	PortugueseSantaclaus              = "Portuguese_SantaClaus"
	PortugueseRudolph                 = "Portuguese_Rudolph"
	PortugueseArnold                  = "Portuguese_Arnold"
	PortugueseCharmingsanta           = "Portuguese_CharmingSanta"
	PortugueseCharminglady            = "Portuguese_CharmingLady"
	PortugueseGhost                   = "Portuguese_Ghost"
	PortugueseHumorouselder           = "Portuguese_HumorousElder"
	PortugueseCalmleader              = "Portuguese_CalmLeader"
	PortugueseGentleteacher           = "Portuguese_GentleTeacher"
	PortugueseEnergeticboy            = "Portuguese_EnergeticBoy"
	PortugueseReliableman             = "Portuguese_ReliableMan"
	PortugueseSereneelder             = "Portuguese_SereneElder"
	PortugueseGrimreaper              = "Portuguese_GrimReaper"
	PortugueseAssertivequeen          = "Portuguese_AssertiveQueen"
	PortugueseWhimsicalgirl           = "Portuguese_WhimsicalGirl"
	PortugueseStressedlady            = "Portuguese_StressedLady"
	PortugueseFriendlyneighbor        = "Portuguese_FriendlyNeighbor"
	PortugueseCaringgirlfriend        = "Portuguese_CaringGirlfriend"
	PortuguesePowerfulsoldier         = "Portuguese_PowerfulSoldier"
	PortugueseFascinatingboy          = "Portuguese_FascinatingBoy"
	PortugueseRomantichusband         = "Portuguese_RomanticHusband"
	PortugueseStrictboss              = "Portuguese_StrictBoss"
	PortugueseInspiringlady           = "Portuguese_InspiringLady"
	PortuguesePlayfulspirit           = "Portuguese_PlayfulSpirit"
	PortugueseElegantgirl             = "Portuguese_ElegantGirl"
	PortugueseCompellinggirl          = "Portuguese_CompellingGirl"
	PortuguesePowerfulveteran         = "Portuguese_PowerfulVeteran"
	PortugueseSensiblemanager         = "Portuguese_SensibleManager"
	PortugueseThoughtfullady          = "Portuguese_ThoughtfulLady"
	PortugueseTheatricalactor         = "Portuguese_TheatricalActor"
	PortugueseFragileboy              = "Portuguese_FragileBoy"
	PortugueseChattygirl              = "Portuguese_ChattyGirl"
	PortugueseConscientiousinstructor = "Portuguese_Conscientiousinstructor"
	PortugueseRationalman             = "Portuguese_RationalMan"
	PortugueseWisescholar             = "Portuguese_WiseScholar"
	PortugueseFranklady               = "Portuguese_FrankLady"
	PortugueseDeterminedmanager       = "Portuguese_DeterminedManager"

	// 法文。
	FrenchMaleSpeechNew    = "French_Male_Speech_New"
	FrenchFemaleNewsAnchor = "French_Female_News Anchor"
	FrenchCasualman        = "French_CasualMan"
	FrenchMovieleadfemale  = "French_MovieLeadFemale"
	FrenchFemaleanchor     = "French_FemaleAnchor"
	FrenchMalenarrator     = "French_MaleNarrator"

	// 印尼文。
	IndonesianSweetgirl        = "Indonesian_SweetGirl"
	IndonesianReservedyoungman = "Indonesian_ReservedYoungMan"
	IndonesianCharminggirl     = "Indonesian_CharmingGirl"
	IndonesianCalmwoman        = "Indonesian_CalmWoman"
	IndonesianConfidentwoman   = "Indonesian_ConfidentWoman"
	IndonesianCaringman        = "Indonesian_CaringMan"
	IndonesianBossyleader      = "Indonesian_BossyLeader"
	IndonesianDeterminedboy    = "Indonesian_DeterminedBoy"
	IndonesianGentlegirl       = "Indonesian_GentleGirl"

	// 德文。
	GermanFriendlyman = "German_FriendlyMan"
	GermanSweetlady   = "German_SweetLady"
	GermanPlayfulman  = "German_PlayfulMan"

	// 俄文。
	RussianHandsomechildhoodfriend = "Russian_HandsomeChildhoodFriend"
	RussianBrightheroine           = "Russian_BrightHeroine"
	RussianAmbitiouswoman          = "Russian_AmbitiousWoman"
	RussianReliableman             = "Russian_ReliableMan"
	RussianCrazyqueen              = "Russian_CrazyQueen"
	RussianPessimisticgirl         = "Russian_PessimisticGirl"
	RussianAttractiveguy           = "Russian_AttractiveGuy"
	RussianBadTemperedboy          = "Russian_Bad-temperedBoy"

	// 意大利文。
	ItalianBraveheroine      = "Italian_BraveHeroine"
	ItalianNarrator          = "Italian_Narrator"
	ItalianWanderingsorcerer = "Italian_WanderingSorcerer"
	ItalianDiligentleader    = "Italian_DiligentLeader"

	// 阿拉伯文。
	ArabicCalmwoman   = "Arabic_CalmWoman"
	ArabicFriendlyguy = "Arabic_FriendlyGuy"

	// 土耳其文。
	TurkishCalmwoman      = "Turkish_CalmWoman"
	TurkishTrustworthyman = "Turkish_Trustworthyman"

	// 乌克兰文。
	UkrainianCalmwoman   = "Ukrainian_CalmWoman"
	UkrainianWisescholar = "Ukrainian_WiseScholar"

	// 荷兰文。
	DutchKindheartedGirl = "Dutch_kindhearted_girl"
	DutchBossyLeader     = "Dutch_bossy_leader"

	// 越南文。
	VietnameseKindheartedGirl = "Vietnamese_kindhearted_girl"

	// 泰文。
	ThaiMale1Sample8   = "Thai_male_1_sample8"
	ThaiMale2Sample2   = "Thai_male_2_sample2"
	ThaiFemale1Sample1 = "Thai_female_1_sample1"
	ThaiFemale2Sample2 = "Thai_female_2_sample2"

	// 波兰文。
	PolishMale1Sample4   = "Polish_male_1_sample4"
	PolishMale2Sample3   = "Polish_male_2_sample3"
	PolishFemale1Sample1 = "Polish_female_1_sample1"
	PolishFemale2Sample3 = "Polish_female_2_sample3"

	// 罗马尼亚文。
	RomanianMale1Sample2   = "Romanian_male_1_sample2"
	RomanianMale2Sample1   = "Romanian_male_2_sample1"
	RomanianFemale1Sample4 = "Romanian_female_1_sample4"
	RomanianFemale2Sample1 = "Romanian_female_2_sample1"

	// 希腊文。
	GreekMale1AV1       = "greek_male_1a_v1"
	GreekFemale1Sample1 = "Greek_female_1_sample1"
	GreekFemale2Sample3 = "Greek_female_2_sample3"

	// 捷克文。
	CzechMale1V1   = "czech_male_1_v1"
	CzechFemale5V7 = "czech_female_5_v7"
	CzechFemale2V2 = "czech_female_2_v2"

	// 芬兰文。
	FinnishMale3V1   = "finnish_male_3_v1"
	FinnishMale1V2   = "finnish_male_1_v2"
	FinnishFemale4V1 = "finnish_female_4_v1"

	// 印地文。
	HindiMale1V2   = "hindi_male_1_v2"
	HindiFemale2V1 = "hindi_female_2_v1"
	HindiFemale1V2 = "hindi_female_1_v2"
)

var catalog = [...]struct{ id, language, name string }{
	{MaleQnQingse, "中文 (普通话)", "青涩青年音色"},
	{MaleQnJingying, "中文 (普通话)", "精英青年音色"},
	{MaleQnBadao, "中文 (普通话)", "霸道青年音色"},
	{MaleQnDaxuesheng, "中文 (普通话)", "青年大学生音色"},
	{FemaleShaonv, "中文 (普通话)", "少女音色"},
	{FemaleYujie, "中文 (普通话)", "御姐音色"},
	{FemaleChengshu, "中文 (普通话)", "成熟女性音色"},
	{FemaleTianmei, "中文 (普通话)", "甜美女性音色"},
	{MaleQnQingseJingpin, "中文 (普通话)", "青涩青年音色-beta"},
	{MaleQnJingyingJingpin, "中文 (普通话)", "精英青年音色-beta"},
	{MaleQnBadaoJingpin, "中文 (普通话)", "霸道青年音色-beta"},
	{MaleQnDaxueshengJingpin, "中文 (普通话)", "青年大学生音色-beta"},
	{FemaleShaonvJingpin, "中文 (普通话)", "少女音色-beta"},
	{FemaleYujieJingpin, "中文 (普通话)", "御姐音色-beta"},
	{FemaleChengshuJingpin, "中文 (普通话)", "成熟女性音色-beta"},
	{FemaleTianmeiJingpin, "中文 (普通话)", "甜美女性音色-beta"},
	{CleverBoy, "中文 (普通话)", "聪明男童"},
	{CuteBoy, "中文 (普通话)", "可爱男童"},
	{LovelyGirl, "中文 (普通话)", "萌萌女童"},
	{CartoonPig, "中文 (普通话)", "卡通猪小琪"},
	{BingjiaoDidi, "中文 (普通话)", "病娇弟弟"},
	{JunlangNanyou, "中文 (普通话)", "俊朗男友"},
	{ChunzhenXuedi, "中文 (普通话)", "纯真学弟"},
	{LengdanXiongzhang, "中文 (普通话)", "冷淡学长"},
	{BadaoShaoye, "中文 (普通话)", "霸道少爷"},
	{TianxinXiaoling, "中文 (普通话)", "甜心小玲"},
	{QiaopiMengmei, "中文 (普通话)", "俏皮萌妹"},
	{WumeiYujie, "中文 (普通话)", "妩媚御姐"},
	{DiadiaXuemei, "中文 (普通话)", "嗲嗲学妹"},
	{DanyaXuejie, "中文 (普通话)", "淡雅学姐"},
	{ChineseMandarinReliableExecutive, "中文 (普通话)", "沉稳高管"},
	{ChineseMandarinNewsAnchor, "中文 (普通话)", "新闻女声"},
	{ChineseMandarinMatureWoman, "中文 (普通话)", "傲娇御姐"},
	{ChineseMandarinUnrestrainedYoungMan, "中文 (普通话)", "不羁青年"},
	{ArrogantMiss, "中文 (普通话)", "嚣张小姐"},
	{RobotArmor, "中文 (普通话)", "机械战甲"},
	{ChineseMandarinKindHeartedAntie, "中文 (普通话)", "热心大婶"},
	{ChineseMandarinHkFlightAttendant, "中文 (普通话)", "港普空姐"},
	{ChineseMandarinHumorousElder, "中文 (普通话)", "搞笑大爷"},
	{ChineseMandarinGentleman, "中文 (普通话)", "温润男声"},
	{ChineseMandarinWarmBestie, "中文 (普通话)", "温暖闺蜜"},
	{ChineseMandarinMaleAnnouncer, "中文 (普通话)", "播报男声"},
	{ChineseMandarinSweetLady, "中文 (普通话)", "甜美女声"},
	{ChineseMandarinSouthernYoungMan, "中文 (普通话)", "南方小哥"},
	{ChineseMandarinWiseWomen, "中文 (普通话)", "阅历姐姐"},
	{ChineseMandarinGentleYouth, "中文 (普通话)", "温润青年"},
	{ChineseMandarinWarmGirl, "中文 (普通话)", "温暖少女"},
	{ChineseMandarinKindHeartedElder, "中文 (普通话)", "花甲奶奶"},
	{ChineseMandarinCuteSpirit, "中文 (普通话)", "憨憨萌兽"},
	{ChineseMandarinRadioHost, "中文 (普通话)", "电台男主播"},
	{ChineseMandarinLyricalVoice, "中文 (普通话)", "抒情男声"},
	{ChineseMandarinStraightforwardBoy, "中文 (普通话)", "率真弟弟"},
	{ChineseMandarinSincereAdult, "中文 (普通话)", "真诚青年"},
	{ChineseMandarinGentleSenior, "中文 (普通话)", "温柔学姐"},
	{ChineseMandarinStubbornFriend, "中文 (普通话)", "嘴硬竹马"},
	{ChineseMandarinCrispGirl, "中文 (普通话)", "清脆少女"},
	{ChineseMandarinPureHeartedBoy, "中文 (普通话)", "清澈邻家弟弟"},
	{ChineseMandarinSoftGirl, "中文 (普通话)", "柔和少女"},
	{CantoneseProfessionalhostF, "中文 (粤语)", "专业女主持"},
	{CantoneseGentlelady, "中文 (粤语)", "温柔女声"},
	{CantoneseProfessionalhostM, "中文 (粤语)", "专业男主持"},
	{CantonesePlayfulman, "中文 (粤语)", "活泼男声"},
	{CantoneseCutegirl, "中文 (粤语)", "可爱女孩"},
	{CantoneseKindwoman, "中文 (粤语)", "善良女声"},
	{SantaClaus, "英文", "Santa Claus"},
	{Grinch, "英文", "Grinch"},
	{Rudolph, "英文", "Rudolph"},
	{Arnold, "英文", "Arnold"},
	{CharmingSanta, "英文", "Charming Santa"},
	{CharmingLady, "英文", "Charming Lady"},
	{SweetGirl, "英文", "Sweet Girl"},
	{CuteElf, "英文", "Cute Elf"},
	{AttractiveGirl, "英文", "Attractive Girl"},
	{SereneWoman, "英文", "Serene Woman"},
	{EnglishTrustworthyMan, "英文", "Trustworthy Man"},
	{EnglishGracefulLady, "英文", "Graceful Lady"},
	{EnglishAussieBloke, "英文", "Aussie Bloke"},
	{EnglishWhisperingGirl, "英文", "Whispering girl"},
	{EnglishDiligentMan, "英文", "Diligent Man"},
	{EnglishGentleVoicedMan, "英文", "Gentle-voiced man"},
	{JapaneseIntellectualsenior, "日文", "Intellectual Senior"},
	{JapaneseDecisiveprincess, "日文", "Decisive Princess"},
	{JapaneseLoyalknight, "日文", "Loyal Knight"},
	{JapaneseDominantman, "日文", "Dominant Man"},
	{JapaneseSeriouscommander, "日文", "Serious Commander"},
	{JapaneseColdqueen, "日文", "Cold Queen"},
	{JapaneseDependablewoman, "日文", "Dependable Woman"},
	{JapaneseGentlebutler, "日文", "Gentle Butler"},
	{JapaneseKindlady, "日文", "Kind Lady"},
	{JapaneseCalmlady, "日文", "Calm Lady"},
	{JapaneseOptimisticyouth, "日文", "Optimistic Youth"},
	{JapaneseGenerousizakayaowner, "日文", "Generous Izakaya Owner"},
	{JapaneseSportystudent, "日文", "Sporty Student"},
	{JapaneseInnocentboy, "日文", "Innocent Boy"},
	{JapaneseGracefulmaiden, "日文", "Graceful Maiden"},
	{KoreanSweetgirl, "韩文", "Sweet Girl"},
	{KoreanCheerfulboyfriend, "韩文", "Cheerful Boyfriend"},
	{KoreanEnchantingsister, "韩文", "Enchanting Sister"},
	{KoreanShygirl, "韩文", "Shy Girl"},
	{KoreanReliablesister, "韩文", "Reliable Sister"},
	{KoreanStrictboss, "韩文", "Strict Boss"},
	{KoreanSassygirl, "韩文", "Sassy Girl"},
	{KoreanChildhoodfriendgirl, "韩文", "Childhood Friend Girl"},
	{KoreanPlayboycharmer, "韩文", "Playboy Charmer"},
	{KoreanElegantprincess, "韩文", "Elegant Princess"},
	{KoreanBravefemalewarrior, "韩文", "Brave Female Warrior"},
	{KoreanBraveyouth, "韩文", "Brave Youth"},
	{KoreanCalmlady, "韩文", "Calm Lady"},
	{KoreanEnthusiasticteen, "韩文", "Enthusiastic Teen"},
	{KoreanSoothinglady, "韩文", "Soothing Lady"},
	{KoreanIntellectualsenior, "韩文", "Intellectual Senior"},
	{KoreanLonelywarrior, "韩文", "Lonely Warrior"},
	{KoreanMaturelady, "韩文", "Mature Lady"},
	{KoreanInnocentboy, "韩文", "Innocent Boy"},
	{KoreanCharmingsister, "韩文", "Charming Sister"},
	{KoreanAthleticstudent, "韩文", "Athletic Student"},
	{KoreanBraveadventurer, "韩文", "Brave Adventurer"},
	{KoreanCalmgentleman, "韩文", "Calm Gentleman"},
	{KoreanWiseelf, "韩文", "Wise Elf"},
	{KoreanCheerfulcooljunior, "韩文", "Cheerful Cool Junior"},
	{KoreanDecisivequeen, "韩文", "Decisive Queen"},
	{KoreanColdyoungman, "韩文", "Cold Young Man"},
	{KoreanMysteriousgirl, "韩文", "Mysterious Girl"},
	{KoreanQuirkygirl, "韩文", "Quirky Girl"},
	{KoreanConsideratesenior, "韩文", "Considerate Senior"},
	{KoreanCheerfullittlesister, "韩文", "Cheerful Little Sister"},
	{KoreanDominantman, "韩文", "Dominant Man"},
	{KoreanAirheadedgirl, "韩文", "Airheaded Girl"},
	{KoreanReliableyouth, "韩文", "Reliable Youth"},
	{KoreanFriendlybigsister, "韩文", "Friendly Big Sister"},
	{KoreanGentleboss, "韩文", "Gentle Boss"},
	{KoreanColdgirl, "韩文", "Cold Girl"},
	{KoreanHaughtylady, "韩文", "Haughty Lady"},
	{KoreanCharmingeldersister, "韩文", "Charming Elder Sister"},
	{KoreanIntellectualman, "韩文", "Intellectual Man"},
	{KoreanCaringwoman, "韩文", "Caring Woman"},
	{KoreanWiseteacher, "韩文", "Wise Teacher"},
	{KoreanConfidentboss, "韩文", "Confident Boss"},
	{KoreanAthleticgirl, "韩文", "Athletic Girl"},
	{KoreanPossessiveman, "韩文", "Possessive Man"},
	{KoreanGentlewoman, "韩文", "Gentle Woman"},
	{KoreanCockyguy, "韩文", "Cocky Guy"},
	{KoreanThoughtfulwoman, "韩文", "Thoughtful Woman"},
	{KoreanOptimisticyouth, "韩文", "Optimistic Youth"},
	{SpanishSerenewoman, "西班牙文", "Serene Woman"},
	{SpanishMaturepartner, "西班牙文", "Mature Partner"},
	{SpanishCaptivatingstoryteller, "西班牙文", "Captivating Storyteller"},
	{SpanishNarrator, "西班牙文", "Narrator"},
	{SpanishWisescholar, "西班牙文", "Wise Scholar"},
	{SpanishKindHeartedgirl, "西班牙文", "Kind-hearted Girl"},
	{SpanishDeterminedmanager, "西班牙文", "Determined Manager"},
	{SpanishBossyleader, "西班牙文", "Bossy Leader"},
	{SpanishReservedyoungman, "西班牙文", "Reserved Young Man"},
	{SpanishConfidentwoman, "西班牙文", "Confident Woman"},
	{SpanishThoughtfulman, "西班牙文", "Thoughtful Man"},
	{SpanishStrongWilledboy, "西班牙文", "Strong-willed Boy"},
	{SpanishSophisticatedlady, "西班牙文", "Sophisticated Lady"},
	{SpanishRationalman, "西班牙文", "Rational Man"},
	{SpanishAnimecharacter, "西班牙文", "Anime Character"},
	{SpanishDeepTonedman, "西班牙文", "Deep-toned Man"},
	{SpanishFussyhostess, "西班牙文", "Fussy hostess"},
	{SpanishSincereteen, "西班牙文", "Sincere Teen"},
	{SpanishFranklady, "西班牙文", "Frank Lady"},
	{SpanishComedian, "西班牙文", "Comedian"},
	{SpanishDebator, "西班牙文", "Debator"},
	{SpanishToughboss, "西班牙文", "Tough Boss"},
	{SpanishWiselady, "西班牙文", "Wise Lady"},
	{SpanishSteadymentor, "西班牙文", "Steady Mentor"},
	{SpanishJovialman, "西班牙文", "Jovial Man"},
	{SpanishSantaclaus, "西班牙文", "Santa Claus"},
	{SpanishRudolph, "西班牙文", "Rudolph"},
	{SpanishIntonategirl, "西班牙文", "Intonate Girl"},
	{SpanishArnold, "西班牙文", "Arnold"},
	{SpanishGhost, "西班牙文", "Ghost"},
	{SpanishHumorouselder, "西班牙文", "Humorous Elder"},
	{SpanishEnergeticboy, "西班牙文", "Energetic Boy"},
	{SpanishWhimsicalgirl, "西班牙文", "Whimsical Girl"},
	{SpanishStrictboss, "西班牙文", "Strict Boss"},
	{SpanishReliableman, "西班牙文", "Reliable Man"},
	{SpanishSereneelder, "西班牙文", "Serene Elder"},
	{SpanishAngryman, "西班牙文", "Angry Man"},
	{SpanishAssertivequeen, "西班牙文", "Assertive Queen"},
	{SpanishCaringgirlfriend, "西班牙文", "Caring Girlfriend"},
	{SpanishPowerfulsoldier, "西班牙文", "Powerful Soldier"},
	{SpanishPassionatewarrior, "西班牙文", "Passionate Warrior"},
	{SpanishChattygirl, "西班牙文", "Chatty Girl"},
	{SpanishRomantichusband, "西班牙文", "Romantic Husband"},
	{SpanishCompellinggirl, "西班牙文", "Compelling Girl"},
	{SpanishPowerfulveteran, "西班牙文", "Powerful Veteran"},
	{SpanishSensiblemanager, "西班牙文", "Sensible Manager"},
	{SpanishThoughtfullady, "西班牙文", "Thoughtful Lady"},
	{PortugueseSentimentallady, "葡萄牙文", "Sentimental Lady"},
	{PortugueseBossyleader, "葡萄牙文", "Bossy Leader"},
	{PortugueseWiselady, "葡萄牙文", "Wise lady"},
	{PortugueseStrongWilledboy, "葡萄牙文", "Strong-willed Boy"},
	{PortugueseDeepVoicedgentleman, "葡萄牙文", "Deep-voiced Gentleman"},
	{PortugueseUpsetgirl, "葡萄牙文", "Upset Girl"},
	{PortuguesePassionatewarrior, "葡萄牙文", "Passionate Warrior"},
	{PortugueseAnimecharacter, "葡萄牙文", "Anime Character"},
	{PortugueseConfidentwoman, "葡萄牙文", "Confident Woman"},
	{PortugueseAngryman, "葡萄牙文", "Angry Man"},
	{PortugueseCaptivatingstoryteller, "葡萄牙文", "Captivating Storyteller"},
	{PortugueseGodfather, "葡萄牙文", "Godfather"},
	{PortugueseReservedyoungman, "葡萄牙文", "Reserved Young Man"},
	{PortugueseSmartyounggirl, "葡萄牙文", "Smart Young Girl"},
	{PortugueseKindHeartedgirl, "葡萄牙文", "Kind-hearted Girl"},
	{PortuguesePompouslady, "葡萄牙文", "Pompous lady"},
	{PortugueseGrinch, "葡萄牙文", "Grinch"},
	{PortugueseDebator, "葡萄牙文", "Debator"},
	{PortugueseSweetgirl, "葡萄牙文", "Sweet Girl"},
	{PortugueseAttractivegirl, "葡萄牙文", "Attractive Girl"},
	{PortugueseThoughtfulman, "葡萄牙文", "Thoughtful Man"},
	{PortuguesePlayfulgirl, "葡萄牙文", "Playful Girl"},
	{PortugueseGorgeouslady, "葡萄牙文", "Gorgeous Lady"},
	{PortugueseLovelylady, "葡萄牙文", "Lovely Lady"},
	{PortugueseSerenewoman, "葡萄牙文", "Serene Woman"},
	{PortugueseSadteen, "葡萄牙文", "Sad Teen"},
	{PortugueseMaturepartner, "葡萄牙文", "Mature Partner"},
	{PortugueseComedian, "葡萄牙文", "Comedian"},
	{PortugueseNaughtyschoolgirl, "葡萄牙文", "Naughty Schoolgirl"},
	{PortugueseNarrator, "葡萄牙文", "Narrator"},
	{PortugueseToughboss, "葡萄牙文", "Tough Boss"},
	{PortugueseFussyhostess, "葡萄牙文", "Fussy hostess"},
	{PortugueseDramatist, "葡萄牙文", "Dramatist"},
	{PortugueseSteadymentor, "葡萄牙文", "Steady Mentor"},
	{PortugueseJovialman, "葡萄牙文", "Jovial Man"},
	{PortugueseCharmingqueen, "葡萄牙文", "Charming Queen"},
	{PortugueseSantaclaus, "葡萄牙文", "Santa Claus"},
	{PortugueseRudolph, "葡萄牙文", "Rudolph"},
	{PortugueseArnold, "葡萄牙文", "Arnold"},
	{PortugueseCharmingsanta, "葡萄牙文", "Charming Santa"},
	{PortugueseCharminglady, "葡萄牙文", "Charming Lady"},
	{PortugueseGhost, "葡萄牙文", "Ghost"},
	{PortugueseHumorouselder, "葡萄牙文", "Humorous Elder"},
	{PortugueseCalmleader, "葡萄牙文", "Calm Leader"},
	{PortugueseGentleteacher, "葡萄牙文", "Gentle Teacher"},
	{PortugueseEnergeticboy, "葡萄牙文", "Energetic Boy"},
	{PortugueseReliableman, "葡萄牙文", "Reliable Man"},
	{PortugueseSereneelder, "葡萄牙文", "Serene Elder"},
	{PortugueseGrimreaper, "葡萄牙文", "Grim Reaper"},
	{PortugueseAssertivequeen, "葡萄牙文", "Assertive Queen"},
	{PortugueseWhimsicalgirl, "葡萄牙文", "Whimsical Girl"},
	{PortugueseStressedlady, "葡萄牙文", "Stressed Lady"},
	{PortugueseFriendlyneighbor, "葡萄牙文", "Friendly Neighbor"},
	{PortugueseCaringgirlfriend, "葡萄牙文", "Caring Girlfriend"},
	{PortuguesePowerfulsoldier, "葡萄牙文", "Powerful Soldier"},
	{PortugueseFascinatingboy, "葡萄牙文", "Fascinating Boy"},
	{PortugueseRomantichusband, "葡萄牙文", "Romantic Husband"},
	{PortugueseStrictboss, "葡萄牙文", "Strict Boss"},
	{PortugueseInspiringlady, "葡萄牙文", "Inspiring Lady"},
	{PortuguesePlayfulspirit, "葡萄牙文", "Playful Spirit"},
	{PortugueseElegantgirl, "葡萄牙文", "Elegant Girl"},
	{PortugueseCompellinggirl, "葡萄牙文", "Compelling Girl"},
	{PortuguesePowerfulveteran, "葡萄牙文", "Powerful Veteran"},
	{PortugueseSensiblemanager, "葡萄牙文", "Sensible Manager"},
	{PortugueseThoughtfullady, "葡萄牙文", "Thoughtful Lady"},
	{PortugueseTheatricalactor, "葡萄牙文", "Theatrical Actor"},
	{PortugueseFragileboy, "葡萄牙文", "Fragile Boy"},
	{PortugueseChattygirl, "葡萄牙文", "Chatty Girl"},
	{PortugueseConscientiousinstructor, "葡萄牙文", "Conscientious Instructor"},
	{PortugueseRationalman, "葡萄牙文", "Rational Man"},
	{PortugueseWisescholar, "葡萄牙文", "Wise Scholar"},
	{PortugueseFranklady, "葡萄牙文", "Frank Lady"},
	{PortugueseDeterminedmanager, "葡萄牙文", "Determined Manager"},
	{FrenchMaleSpeechNew, "法文", "Level-Headed Man"},
	{FrenchFemaleNewsAnchor, "法文", "Patient Female Presenter"},
	{FrenchCasualman, "法文", "Casual Man"},
	{FrenchMovieleadfemale, "法文", "Movie Lead Female"},
	{FrenchFemaleanchor, "法文", "Female Anchor"},
	{FrenchMalenarrator, "法文", "Male Narrator"},
	{IndonesianSweetgirl, "印尼文", "Sweet Girl"},
	{IndonesianReservedyoungman, "印尼文", "Reserved Young Man"},
	{IndonesianCharminggirl, "印尼文", "Charming Girl"},
	{IndonesianCalmwoman, "印尼文", "Calm Woman"},
	{IndonesianConfidentwoman, "印尼文", "Confident Woman"},
	{IndonesianCaringman, "印尼文", "Caring Man"},
	{IndonesianBossyleader, "印尼文", "Bossy Leader"},
	{IndonesianDeterminedboy, "印尼文", "Determined Boy"},
	{IndonesianGentlegirl, "印尼文", "Gentle Girl"},
	{GermanFriendlyman, "德文", "Friendly Man"},
	{GermanSweetlady, "德文", "Sweet Lady"},
	{GermanPlayfulman, "德文", "Playful Man"},
	{RussianHandsomechildhoodfriend, "俄文", "Handsome Childhood Friend"},
	{RussianBrightheroine, "俄文", "Bright Queen"},
	{RussianAmbitiouswoman, "俄文", "Ambitious Woman"},
	{RussianReliableman, "俄文", "Reliable Man"},
	{RussianCrazyqueen, "俄文", "Crazy Girl"},
	{RussianPessimisticgirl, "俄文", "Pessimistic Girl"},
	{RussianAttractiveguy, "俄文", "Attractive Guy"},
	{RussianBadTemperedboy, "俄文", "Bad-tempered Boy"},
	{ItalianBraveheroine, "意大利文", "Brave Heroine"},
	{ItalianNarrator, "意大利文", "Narrator"},
	{ItalianWanderingsorcerer, "意大利文", "Wandering Sorcerer"},
	{ItalianDiligentleader, "意大利文", "Diligent Leader"},
	{ArabicCalmwoman, "阿拉伯文", "Calm Woman"},
	{ArabicFriendlyguy, "阿拉伯文", "Friendly Guy"},
	{TurkishCalmwoman, "土耳其文", "Calm Woman"},
	{TurkishTrustworthyman, "土耳其文", "Trustworthy man"},
	{UkrainianCalmwoman, "乌克兰文", "Calm Woman"},
	{UkrainianWisescholar, "乌克兰文", "Wise Scholar"},
	{DutchKindheartedGirl, "荷兰文", "Kind-hearted girl"},
	{DutchBossyLeader, "荷兰文", "Bossy leader"},
	{VietnameseKindheartedGirl, "越南文", "Kind-hearted girl"},
	{ThaiMale1Sample8, "泰文", "Serene Man"},
	{ThaiMale2Sample2, "泰文", "Friendly Man"},
	{ThaiFemale1Sample1, "泰文", "Confident Woman"},
	{ThaiFemale2Sample2, "泰文", "Energetic Woman"},
	{PolishMale1Sample4, "波兰文", "Male Narrator"},
	{PolishMale2Sample3, "波兰文", "Male Anchor"},
	{PolishFemale1Sample1, "波兰文", "Calm Woman"},
	{PolishFemale2Sample3, "波兰文", "Casual Woman"},
	{RomanianMale1Sample2, "罗马尼亚文", "Reliable Man"},
	{RomanianMale2Sample1, "罗马尼亚文", "Energetic Youth"},
	{RomanianFemale1Sample4, "罗马尼亚文", "Optimistic Youth"},
	{RomanianFemale2Sample1, "罗马尼亚文", "Gentle Woman"},
	{GreekMale1AV1, "希腊文", "Thoughtful Mentor"},
	{GreekFemale1Sample1, "希腊文", "Gentle Lady"},
	{GreekFemale2Sample3, "希腊文", "Girl Next Door"},
	{CzechMale1V1, "捷克文", "Assured Presenter"},
	{CzechFemale5V7, "捷克文", "Steadfast Narrator"},
	{CzechFemale2V2, "捷克文", "Elegant Lady"},
	{FinnishMale3V1, "芬兰文", "Upbeat Man"},
	{FinnishMale1V2, "芬兰文", "Friendly Boy"},
	{FinnishFemale4V1, "芬兰文", "Assetive Woman"},
	{HindiMale1V2, "印地文", "Trustworthy Advisor"},
	{HindiFemale2V1, "印地文", "Tranquil Woman"},
	{HindiFemale1V2, "印地文", "News Anchor"},
}
