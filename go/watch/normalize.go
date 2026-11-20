package watch

// 哪些字节不该参与比对。
//
// 页面里有大量天天变但不是「内容」的东西：构建号、脚本指纹、时间戳。
// 不过滤的话每天都会报「变了」，人很快就会无视提醒——
// 而一个被无视的提醒等于没有提醒。
//
// 教训：规则必须窄。把「主版本号 + 时间戳」压得太宽，会连价格数字一起吞掉。
// 宁可漏过滤（偶尔多报一次），不可误过滤（真变了却看不见）。

import "regexp"

var volatilePatterns = []*regexp.Regexp{
	// 资源指纹：主文件名后跟 8 位以上十六进制，再跟脚本后缀。
	// 例如 main.3f9a2c.js、app.9b8e7d6c5.css
	regexp.MustCompile(`[A-Za-z][\w-]*\.[0-9a-f]{8,25}\.(?:js|css|woff2?)`),

	// 时间戳。只吃日期本身，两侧的数字一律留着——
	// 「2026-11-20 输入 1元」里，输入价必须留下来比对。
	regexp.MustCompile(`\d{4}-\d{2}-\d{2}(?:T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z?)?`),

	// 「最后更新 3 分钟前」这类相对时间。
	regexp.MustCompile(`(?i)last\s+(?:updated|modified)[^<]{0,40}`),

	// nonce / csrf token。
	regexp.MustCompile(`(?i)(?:nonce|csrf[-_]?token)="[^"]*"`),
}
