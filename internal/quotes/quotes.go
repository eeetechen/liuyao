package quotes

import (
	"math/rand"
	"time"

	"liuyao/internal/calendar"
)

type Quote struct {
	Text   string `json:"text"`
	Source string `json:"source"`
	Tag    string `json:"tag"`
}

var pool = []Quote{
	{Text: "天行健，君子以自强不息；地势坤，君子以厚德载物。", Source: "《周易·乾坤》", Tag: "乾坤"},
	{Text: "穷则变，变则通，通则久。", Source: "《周易·系辞下》", Tag: "变通"},
	{Text: "潜龙勿用，阳在下也；见龙在田，德施普也。", Source: "《周易·乾卦》", Tag: "时机"},
	{Text: "谦谦君子，卑以自牧也。满招损，谦受益。", Source: "《周易·谦卦》", Tag: "谦和"},
	{Text: "君子藏器于身，待时而动，何不利之有。", Source: "《周易·系辞下》", Tag: "蓄势"},
	{Text: "善不积不足以成名，恶不积不足以灭身。", Source: "《周易·系辞下》", Tag: "积累"},
	{Text: "二人同心，其利断金；同心之言，其臭如兰。", Source: "《周易·系辞上》", Tag: "同心"},
	{Text: "安而不忘危，存而不忘亡，治而不忘乱。", Source: "《周易·系辞下》", Tag: "居安"},
	{Text: "易穷则变，顺天应人，察微知著而后行。", Source: "《易经》心得", Tag: "洞察"},
	{Text: "尺蠖之屈，以求信也；龙蛇之蛰，以存身也。", Source: "《周易·系辞下》", Tag: "蛰伏"},
	{Text: "心诚则灵，念定则明；一念不杂，卦象自显。", Source: "《卜筮正宗》", Tag: "起卦"},
	{Text: "吉凶悔吝者，生乎动者也。", Source: "《周易·系辞上》", Tag: "动静"},
	{Text: "君子以见善则迁，有过则改。", Source: "《周易·益卦》", Tag: "修身"},
	{Text: "履霜，坚冰至。见微知著，防患未然。", Source: "《周易·坤卦》", Tag: "先机"},
	{Text: "无平不陂，无往不复，艰贞无咎。", Source: "《周易·泰卦》", Tag: "循环"},
	{Text: "云雷屯，君子以经纶。初创虽难，守正终成。", Source: "《周易·屯卦》", Tag: "开拓"},
	{Text: "终日乾乾，夕惕若，厉无咎。", Source: "《周易·乾卦》", Tag: "慎行"},
	{Text: "同声相应，同气相求；水流湿，火就燥。", Source: "《周易·乾文言》", Tag: "感应"},
}

// DailyQuote returns a deterministic quote for the current UTC+8 day.
func DailyQuote(now time.Time) Quote {
	local := now.In(calendar.EastEightLocation())
	idx := (local.Year()*372 + int(local.Month())*31 + local.Day()) % len(pool)
	return pool[idx]
}

// RandomQuote returns a random quote (avoiding currentText when possible).
func RandomQuote(currentText string) Quote {
	if len(pool) <= 1 {
		return pool[0]
	}
	for i := 0; i < 6; i++ {
		q := pool[rand.Intn(len(pool))]
		if q.Text != currentText {
			return q
		}
	}
	return pool[0]
}
