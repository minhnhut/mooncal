package calendar

import (
	"time"

	"github.com/6tail/lunar-go/calendar"
)

// YiJiInfo contains auspicious and inauspicious activities for a day
type YiJiInfo struct {
	Yi []string // Auspicious activities (宜)
	Ji []string // Inauspicious activities (忌)
}

// LunarInfo contains all lunar calendar information from lunar-go
type LunarInfo struct {
	// Basic lunar date
	Year        int
	Month       int
	Day         int
	IsLeapMonth bool

	// Can Chi
	YearGanZhi  string // e.g., "Ất Tỵ"
	MonthGanZhi string
	DayGanZhi   string

	// Zodiac
	YearAnimal string // e.g., "Tỵ"
	DayAnimal  string

	// Directions (Hướng xuất hành)
	PositionXi  string // 喜神 Hỷ Thần
	PositionFu  string // 福神 Phúc Thần
	PositionCai string // 財神 Tài Thần

	// Clash and Evil
	DayChong    string // 冲 - Clash animal
	DaySha      string // 煞 - Evil direction
	ChongDesc   string // Full clash description

	// Yi Ji activities
	Yi []string
	Ji []string

	// Spirits
	JiShen   []string // Auspicious spirits
	XiongSha []string // Evil spirits
}

// Direction mappings (Chinese to Vietnamese)
var directionMap = map[string]string{
	"东":  "Đông",
	"西":  "Tây",
	"南":  "Nam",
	"北":  "Bắc",
	"东北": "Đông Bắc",
	"东南": "Đông Nam",
	"西北": "Tây Bắc",
	"西南": "Tây Nam",
	"正东": "Đông",
	"正西": "Tây",
	"正南": "Nam",
	"正北": "Bắc",
	// Bagua directions
	"坎": "Bắc",
	"艮": "Đông Bắc",
	"震": "Đông",
	"巽": "Đông Nam",
	"离": "Nam",
	"坤": "Tây Nam",
	"兑": "Tây",
	"乾": "Tây Bắc",
}

// Animal mappings (Chinese to Vietnamese)
var animalMap = map[string]string{
	"鼠": "Tý",
	"牛": "Sửu",
	"虎": "Dần",
	"兔": "Mão",
	"龙": "Thìn",
	"蛇": "Tỵ",
	"马": "Ngọ",
	"羊": "Mùi",
	"猴": "Thân",
	"鸡": "Dậu",
	"狗": "Tuất",
	"猪": "Hợi",
	// Branch characters
	"子": "Tý",
	"丑": "Sửu",
	"寅": "Dần",
	"卯": "Mão",
	"辰": "Thìn",
	"巳": "Tỵ",
	"午": "Ngọ",
	"未": "Mùi",
	"申": "Thân",
	"酉": "Dậu",
	"戌": "Tuất",
	"亥": "Hợi",
}

// Stem mappings (Chinese to Vietnamese)
var stemMap = map[string]string{
	"甲": "Giáp",
	"乙": "Ất",
	"丙": "Bính",
	"丁": "Đinh",
	"戊": "Mậu",
	"己": "Kỷ",
	"庚": "Canh",
	"辛": "Tân",
	"壬": "Nhâm",
	"癸": "Quý",
}

func translateDirection(chinese string) string {
	if vn, ok := directionMap[chinese]; ok {
		return vn
	}
	return chinese
}

func translateAnimal(chinese string) string {
	if vn, ok := animalMap[chinese]; ok {
		return vn
	}
	return chinese
}

func translateGanZhi(chinese string) string {
	if len(chinese) < 2 {
		return chinese
	}
	// GanZhi is 2 characters: Stem + Branch
	runes := []rune(chinese)
	stem := string(runes[0])
	branch := string(runes[1])

	vnStem := stem
	vnBranch := branch
	if s, ok := stemMap[stem]; ok {
		vnStem = s
	}
	if b, ok := animalMap[branch]; ok {
		vnBranch = b
	}
	return vnStem + " " + vnBranch
}

// GetLunarInfo returns comprehensive lunar calendar info using lunar-go
func GetLunarInfo(t time.Time) LunarInfo {
	solar := calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day())
	lunar := solar.GetLunar()

	// lunar-go follows the Chinese calendar (UTC+8), so dates and month names
	// come from our own Vietnamese (UTC+7) conversion.
	vn := GetLunarDate(t)

	info := LunarInfo{
		Year:        vn.Year,
		Month:       vn.Month,
		Day:         vn.Day,
		IsLeapMonth: vn.IsLeapMonth,

		YearGanZhi:  vn.CanChi,
		MonthGanZhi: GetMonthCanChi(vn),
		DayGanZhi:   translateGanZhi(lunar.GetDayInGanZhi()),

		YearAnimal: translateAnimal(lunar.GetYearZhi()),
		DayAnimal:  translateAnimal(lunar.GetDayZhi()),

		PositionXi:  translateDirection(lunar.GetPositionXiDesc()),
		PositionFu:  translateDirection(lunar.GetPositionFuDesc()),
		PositionCai: translateDirection(lunar.GetPositionCaiDesc()),

		DayChong:  translateAnimal(lunar.GetDayChong()),
		DaySha:    translateDirection(lunar.GetDaySha()),
		ChongDesc: lunar.GetDayChongDesc(),
	}

	// Get Yi (auspicious activities)
	yiList := lunar.GetDayYi()
	for e := yiList.Front(); e != nil; e = e.Next() {
		if activity, ok := e.Value.(string); ok {
			translated := translateActivity(activity)
			if translated != "" {
				info.Yi = append(info.Yi, translated)
			}
		}
	}

	// Get Ji (inauspicious activities)
	jiList := lunar.GetDayJi()
	for e := jiList.Front(); e != nil; e = e.Next() {
		if activity, ok := e.Value.(string); ok {
			translated := translateActivity(activity)
			if translated != "" {
				info.Ji = append(info.Ji, translated)
			}
		}
	}

	// Get spirits
	jiShenList := lunar.GetDayJiShen()
	for e := jiShenList.Front(); e != nil; e = e.Next() {
		if spirit, ok := e.Value.(string); ok && !dayStars[spirit] {
			if translated := translateSpirit(spirit); translated != "" {
				info.JiShen = append(info.JiShen, translated)
			}
		}
	}

	xiongShaList := lunar.GetDayXiongSha()
	for e := xiongShaList.Front(); e != nil; e = e.Next() {
		if spirit, ok := e.Value.(string); ok && !dayStars[spirit] {
			if translated := translateSpirit(spirit); translated != "" {
				info.XiongSha = append(info.XiongSha, translated)
			}
		}
	}

	return info
}

// Chinese to Vietnamese activity mapping
var activityMap = map[string]string{
	// Rituals & Worship (祭祀相關)
	"祭祀":   "Cúng tế",
	"祈福":   "Cầu phúc",
	"求嗣":   "Cầu tự",
	"开光":   "Khai quang",
	"塑绘":   "Tạc tượng",
	"齐醮":   "Trai tiếu",
	"斋醮":   "Trai đàn",
	"沐浴":   "Tắm gội",
	"酬神":   "Tạ lễ",
	"造庙":   "Xây miếu",
	"祀灶":   "Cúng táo",
	"焚香":   "Đốt hương",
	"谢土":   "Tạ thổ",
	"出火":   "Xuất hỏa",
	"雕刻":   "Điêu khắc",

	// Marriage & Family (婚姻家庭)
	"嫁娶":   "Cưới hỏi",
	"订婚":   "Đính hôn",
	"纳采":   "Nạp thái",
	"问名":   "Vấn danh",
	"纳婿":   "Nhận rể",
	"归宁":   "Về thăm nhà",
	"安床":   "Đặt giường",
	"合帐":   "Căng màn",
	"冠笄":   "Lễ trưởng thành",
	"订盟":   "Ăn hỏi",
	"进人口": "Nhận người",
	"裁衣":   "Cắt may",
	"挽面":   "Trang điểm",
	"开容":   "Làm đẹp",

	// Burial & Tomb (喪葬墓地)
	"修坟":   "Sửa mộ",
	"启钻":   "Khởi toàn",
	"破土":   "Phá thổ (mộ)",
	"安葬":   "An táng",
	"立碑":   "Dựng bia",
	"成服":   "Thành phục",
	"除服":   "Trừ phục",
	"开生坟": "Đào mộ",
	"合寿木": "Đóng quan",
	"入殓":   "Nhập liệm",
	"移柩":   "Di quan",
	"普渡":   "Cúng cô hồn",

	// House & Construction (房屋建造)
	"入宅":     "Nhập trạch",
	"安香":     "Đặt bàn thờ",
	"安门":     "Đặt cửa",
	"修造":     "Tu sửa",
	"起基":     "Đặt móng",
	"动土":     "Động thổ",
	"上梁":     "Thượng lương",
	"竖柱":     "Dựng cột",
	"开井开池": "Đào giếng",
	"作陂放水": "Đắp đập",
	"拆卸":     "Phá dỡ",
	"破屋":     "Phá nhà",
	"坏垣":     "Phá tường",
	"补垣":     "Sửa tường",
	"伐木做梁": "Đốn gỗ làm xà",
	"作灶":     "Đặt bếp",
	"解除":     "Giải trừ",
	"开柱眼":   "Khoan cột",
	"穿屏扇架": "Làm vách",
	"盖屋合脊": "Lợp mái",
	"开厕":     "Làm nhà vệ sinh",
	"造仓":     "Xây kho",
	"塞穴":     "Lấp hang",
	"平治道涂": "Làm đường",
	"造桥":     "Xây cầu",
	"作厕":     "Xây nhà vệ sinh",
	"筑堤":     "Đắp đê",
	"开池":     "Đào ao",
	"伐木":     "Đốn gỗ",
	"开渠":     "Đào kênh",
	"掘井":     "Đào giếng",
	"扫舍":     "Dọn nhà",
	"放水":     "Tháo nước",
	"造屋":     "Xây nhà",
	"合脊":     "Lợp nóc",
	"造畜稠":   "Làm chuồng",
	"修门":     "Sửa cửa",
	"定磉":     "Đặt đá kê",
	"作梁":     "Làm xà",
	"修饰垣墙": "Sửa tường rào",
	"架马":     "Dựng giàn",

	// Business & Finance (商業財務)
	"开市":   "Khai trương",
	"挂匾":   "Treo biển",
	"纳财":   "Thu tài",
	"求财":   "Cầu tài",
	"开仓":   "Mở kho",
	"买车":   "Mua xe",
	"置产":   "Mua tài sản",
	"雇佣":   "Thuê mướn",
	"出货财": "Xuất hàng",
	"安机械": "Đặt máy móc",
	"造车器": "Làm xe",
	"经络":   "Dệt vải",
	"酝酿":   "Ủ rượu",
	"作染":   "Nhuộm vải",
	"鼓铸":   "Đúc kim loại",
	"造船":   "Đóng thuyền",
	"割蜜":   "Thu mật ong",

	// Agriculture & Animals (農業畜牧)
	"栽种":   "Trồng cây",
	"取渔":   "Đánh bắt cá",
	"结网":   "Đan lưới",
	"牧养":   "Chăn nuôi",
	"安碓磑": "Đặt cối xay",
	"纳畜":   "Mua gia súc",
	"捕捉":   "Săn bắt",
	"畋猎":   "Đi săn",
	"教牛马": "Huấn luyện gia súc",

	// Education & Social (教育社交)
	"习艺":   "Học nghề",
	"入学":   "Nhập học",
	"理发":   "Cắt tóc",
	"探病":   "Thăm bệnh",
	"见贵":   "Gặp quý nhân",
	"会亲友": "Họp mặt",
	"会友":   "Gặp bạn",
	"赴任":   "Nhậm chức",

	// Travel & Movement (出行移動)
	"乘船":     "Đi thuyền",
	"渡水":     "Qua sông",
	"出行":     "Xuất hành",
	"移徙":     "Chuyển nhà",
	"分居":     "Phân chia",
	"归岫":     "Trở về",

	// Health & Body (健康身體)
	"针灸":     "Châm cứu",
	"剃头":     "Cạo đầu",
	"整手足甲": "Cắt móng",
	"求医":     "Khám bệnh",
	"治病":     "Chữa bệnh",
	"求医疗病": "Chữa trị",

	// Legal & Others (法律其他)
	"词讼":   "Kiện tụng",
	"起基动土": "Khởi công xây dựng",
	"破屋坏垣": "Phá dỡ nhà cửa",
	"盖屋":   "Lợp nhà",
	"造仓库": "Xây kho",
	"立券交易": "Ký kết giao dịch",
	"交易":   "Giao dịch",
	"立券":   "Ký hợp đồng",
	"安机":   "Lắp máy",

	// Special/Warning (特殊警告)
	"诸事不宜": "Không nên làm gì",
	"馀事勿取": "Việc khác không nên",
	"行丧":     "Để tang",
	"断蚁":     "Diệt côn trùng",
	"无":       "",
}

// translateActivity converts Chinese activity to Vietnamese
func translateActivity(chinese string) string {
	if vn, ok := activityMap[chinese]; ok {
		return vn
	}
	return chinese // Return original if no mapping
}

// GetDayYiJi returns auspicious and inauspicious activities for a given date
func GetDayYiJi(year, month, day int) YiJiInfo {
	solar := calendar.NewSolarFromYmd(year, month, day)
	lunar := solar.GetLunar()

	yiList := lunar.GetDayYi()
	jiList := lunar.GetDayJi()

	yi := make([]string, 0)
	ji := make([]string, 0)

	// Convert Yi (auspicious) to Vietnamese
	for e := yiList.Front(); e != nil; e = e.Next() {
		if activity, ok := e.Value.(string); ok {
			translated := translateActivity(activity)
			if translated != "" {
				yi = append(yi, translated)
			}
		}
	}

	// Convert Ji (inauspicious) to Vietnamese
	for e := jiList.Front(); e != nil; e = e.Next() {
		if activity, ok := e.Value.(string); ok {
			translated := translateActivity(activity)
			if translated != "" {
				ji = append(ji, translated)
			}
		}
	}

	return YiJiInfo{
		Yi: yi,
		Ji: ji,
	}
}

// GetJiShenXiongSha returns auspicious spirits and evil spirits for a day
type ShenShaInfo struct {
	JiShen   []string // Auspicious spirits (吉神宜趨)
	XiongSha []string // Evil spirits (凶煞宜忌)
}

// dayStars are the 12 Hoàng Đạo / Hắc Đạo stars as lunar-go names them. It picks
// the day's star by solar-term month, while GetHoangDao uses the lunar month, so
// GetLunarInfo leaves them out rather than list a star that contradicts it.
var dayStars = map[string]bool{
	"青龙": true, "明堂": true, "天刑": true, "朱雀": true,
	"金匮": true, "宝光": true, "白虎": true, "玉堂": true,
	"天牢": true, "元武": true, "司命": true, "勾陈": true,
}

// Spirit name mappings to Vietnamese
var spiritMap = map[string]string{
	// Auspicious spirits (吉神)
	"天德":   "Thiên Đức",
	"月德":   "Nguyệt Đức",
	"天德合": "Thiên Đức Hợp",
	"月德合": "Nguyệt Đức Hợp",
	"天恩":   "Thiên Ân",
	"母仓":   "Mẫu Thương",
	"时阳":   "Thời Dương",
	"生气":   "Sinh Khí",
	"益后":   "Ích Hậu",
	"青龙":   "Thanh Long",
	"明堂":   "Minh Đường",
	"金匮":   "Kim Quỹ",
	"天刑":   "Thiên Hình",
	"朱雀":   "Chu Tước",
	"金贵":   "Kim Quý",
	"玉堂":   "Ngọc Đường",
	"天牢":   "Thiên Lao",
	"玄武":   "Huyền Vũ",
	"司命":   "Tư Mệnh",
	"勾陈":   "Câu Trần",
	"天赦":   "Thiên Xá",
	"天愿":   "Thiên Nguyện",
	"月空":   "Nguyệt Không",
	"四相":   "Tứ Tướng",
	"时德":   "Thời Đức",
	"王日":   "Vương Nhật",
	"民日":   "Dân Nhật",
	"三合":   "Tam Hợp",
	"天喜":   "Thiên Hỷ",
	"天医":   "Thiên Y",
	"福德":   "Phúc Đức",
	"福生":   "Phúc Sinh",
	"天仓":   "Thiên Thương",
	"要安":   "Yếu An",
	"驿马":   "Dịch Mã",
	"天马":   "Thiên Mã",
	"天后":   "Thiên Hậu",
	"解神":   "Giải Thần",
	"五合":   "Ngũ Hợp",
	"六合":   "Lục Hợp",
	"普护":   "Phổ Hộ",
	"天巫":   "Thiên Vu",
	"圣心":   "Thánh Tâm",
	"五富":   "Ngũ Phú",
	"不将":   "Bất Tương",
	"敬安":   "Kính An",
	"玉宇":   "Ngọc Vũ",
	"鸣犬":   "Minh Khuyển",

	// Evil spirits (凶煞)
	"月破":   "Nguyệt Phá",
	"大耗":   "Đại Hao",
	"灾煞":   "Tai Sát",
	"天火":   "Thiên Hỏa",
	"月厌":   "Nguyệt Yếm",
	"地火":   "Địa Hỏa",
	"四废":   "Tứ Phế",
	"大煞":   "Đại Sát",
	"大败":   "Đại Bại",
	"咸池":   "Hàm Trì",
	"小耗":   "Tiểu Hao",
	"五虚":   "Ngũ Hư",
	"土符":   "Thổ Phù",
	"归忌":   "Quy Kỵ",
	"血忌":   "Huyết Kỵ",
	"月煞":   "Nguyệt Sát",
	"月虚":   "Nguyệt Hư",
	"血支":   "Huyết Chi",
	"天贼":   "Thiên Tặc",
	"五离":   "Ngũ Ly",
	"地囊":   "Địa Nang",
	"月害":   "Nguyệt Hại",
	"天吏":   "Thiên Lại",
	"死神":   "Tử Thần",
	"死气":   "Tử Khí",
	"游祸":   "Du Họa",
	"九坎":   "Cửu Khảm",
	"九焦":   "Cửu Tiêu",
	"九空":   "Cửu Không",
	"往亡":   "Vãng Vong",
	"重日":   "Trùng Nhật",
	"复日":   "Phục Nhật",
	"受死":   "Thụ Tử",
	"岁薄":   "Tuế Bạc",
	"逐阵":   "Trục Trận",
	"阴阳俱错": "Âm Dương Câu Thác",
	"厌对":   "Yếm Đối",
	"招摇":   "Chiêu Diêu",
	"八专":   "Bát Chuyên",
	"触水龙": "Xúc Thủy Long",
	"地曹":   "Địa Tào",
	"河魁":   "Hà Khôi",
	"五墓":   "Ngũ Mộ",
	"白虎":   "Bạch Hổ",
	"小红沙": "Tiểu Hồng Sa",
	"刀砧":   "Đao Châm",
	"木马":   "Mộc Mã",
	"破败":   "Phá Bại",
	"勾绞":   "Câu Giảo",
	"相日":   "Tướng Nhật",
	"吉期":   "Cát Kỳ",
	"劫煞":   "Kiếp Sát",
	"月恩":   "Nguyệt Ân",
	"四击":   "Tứ Kích",
	"天罡":   "Thiên Cương",
	"阳德":   "Dương Đức",
	"守日":   "Thủ Nhật",
	"吉庆":   "Cát Khánh",
	"阴德":   "Âm Đức",
	"续世":   "Tục Thế",
	"除神":   "Trừ Thần",
	"官日":   "Quan Nhật",
	"六仪":   "Lục Nghi",
	"不守塚": "Bất Thủ Trủng",
	"天瘟":   "Thiên Ôn",
	"荒芜":   "Hoang Vu",
	"四穷":   "Tứ Cùng",
	"四忌":   "Tứ Kỵ",
	"建":     "Kiến",
	"除":     "Trừ",
	"满":     "Mãn",
	"平":     "Bình",
	"定":     "Định",
	"执":     "Chấp",
	"破":     "Phá",
	"危":     "Nguy",
	"成":     "Thành",
	"收":     "Thu",
	"开":     "Khai",
	"闭":     "Bế",

	// Less common spirits
	"七符": "Thất Phù",
	"七鸟": "Thất Điểu",
	"三丧": "Tam Tang",
	"三阴": "Tam Âm",
	"临日": "Lâm Nhật",
	"九虎": "Cửu Hổ",
	"了戾": "Liễu Lệ",
	"八风": "Bát Phong",
	"八龙": "Bát Long",
	"六蛇": "Lục Xà",
	"单阴": "Đơn Âm",
	"四离": "Tứ Ly",
	"四耗": "Tứ Hao",
	"土府": "Thổ Phủ",
	"大会": "Đại Hội",
	"大时": "Đại Thời",
	"大退": "Đại Thoái",
	"天狗": "Thiên Cẩu",
	"天符": "Thiên Phù",
	"孤辰": "Cô Thần",
	"孤阳": "Cô Dương",
	"小会": "Tiểu Hội",
	"小时": "Tiểu Thời",
	"成日": "Thành Nhật",
	"时阴": "Thời Âm",
	"月刑": "Nguyệt Hình",
	"月建": "Nguyệt Kiến",
	"纯阳": "Thuần Dương",
	"纯阴": "Thuần Âm",
	"绝阳": "Tuyệt Dương",
	"绝阴": "Tuyệt Âm",
	"致死": "Trí Tử",
	"行狠": "Hành Ngận",
	"解除": "Giải Trừ",
	"金堂": "Kim Đường",
	"阳破阴冲": "Dương Phá Âm Xung",
	"阳错": "Dương Thác",
	"阳错阴冲": "Dương Thác Âm Xung",
	"阴位": "Âm Vị",
	"阴神": "Âm Thần",
	"阴道冲阳": "Âm Đạo Xung Dương",
	"阴错": "Âm Thác",
	"阴阳交破": "Âm Dương Giao Phá",
	"阴阳击冲": "Âm Dương Kích Xung",
	"鬼哭": "Quỷ Khốc",
	"鸣吠": "Minh Phệ",
	"鸣吠对": "Minh Phệ Đối",
	"宝光": "Bảo Quang",
	"元武": "Huyền Vũ",
	"无": "", // "none" placeholder
}

func translateSpirit(chinese string) string {
	if vn, ok := spiritMap[chinese]; ok {
		return vn
	}
	return chinese
}

// GetDayShenSha returns auspicious and evil spirits for a given date
func GetDayShenSha(year, month, day int) ShenShaInfo {
	solar := calendar.NewSolarFromYmd(year, month, day)
	lunar := solar.GetLunar()

	jiShenList := lunar.GetDayJiShen()
	xiongShaList := lunar.GetDayXiongSha()

	jiShen := make([]string, 0)
	xiongSha := make([]string, 0)

	for e := jiShenList.Front(); e != nil; e = e.Next() {
		if spirit, ok := e.Value.(string); ok {
			if translated := translateSpirit(spirit); translated != "" {
				jiShen = append(jiShen, translated)
			}
		}
	}

	for e := xiongShaList.Front(); e != nil; e = e.Next() {
		if spirit, ok := e.Value.(string); ok {
			if translated := translateSpirit(spirit); translated != "" {
				xiongSha = append(xiongSha, translated)
			}
		}
	}

	return ShenShaInfo{
		JiShen:   jiShen,
		XiongSha: xiongSha,
	}
}
