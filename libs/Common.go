package libs

import (
	"net/http"
	"strings"
)

// IsMobileRequest 判断 HTTP 请求是否来自移动设备；nil 请求按 PC 处理。
func IsMobileRequest(request *http.Request) bool {
	if request == nil {
		return false
	}
	ua := strings.ToLower(request.UserAgent())
	mobile := false
	for _, marker := range []string{"up.browser", "up.link", "mmp", "symbian", "smartphone", "midp", "wap", "phone", "iphone", "ipad", "ipod", "android", "xoom"} {
		if strings.Contains(ua, marker) {
			mobile = true
			break
		}
	}
	if strings.Contains(strings.ToLower(request.Header.Get("Accept")), "application/vnd.wap.xhtml+xml") ||
		request.Header.Values("X-Wap-Profile") != nil || request.Header.Values("Profile") != nil ||
		strings.Contains(strings.ToLower(request.Header.Get("All-Http")), "operamini") {
		mobile = true
	}
	prefix := ua
	if len(prefix) > 4 {
		prefix = prefix[:4]
	}
	for _, agent := range []string{"w3c ", "acs-", "alav", "alca", "amoi", "audi", "avan", "benq", "bird", "blac", "blaz", "brew", "cell", "cldc", "cmd-", "dang", "doco", "eric", "hipt", "inno", "ipaq", "java", "jigs", "kddi", "keji", "leno", "lg-c", "lg-d", "lg-g", "lge-", "maui", "maxo", "midp", "mits", "mmef", "mobi", "mot-", "moto", "mwbp", "nec-", "newt", "noki", "oper", "palm", "pana", "pant", "phil", "play", "port", "prox", "qwap", "sage", "sams", "sany", "sch-", "sec-", "send", "seri", "sgh-", "shar", "sie-", "siem", "smal", "smar", "sony", "sph-", "symb", "t-mo", "teli", "tim-", "tosh", "tsm-", "upg1", "upsi", "vk-v", "voda", "wap-", "wapa", "wapi", "wapp", "wapr", "webc", "winw", "xda", "xda-"} {
		if prefix == agent {
			mobile = true
			break
		}
	}
	if strings.Contains(ua, "windows") {
		mobile = false
	}
	if strings.Contains(ua, "windows phone") {
		mobile = true
	}
	return mobile
}
