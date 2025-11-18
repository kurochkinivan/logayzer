package nginx_config

import _ "embed"

//go:embed nginx.conf
var NGINXConf []byte
var NGINXLogFormatName = "main"
var NGINXTimeLayout = "02/Jan/2006:15:04:05 -0700"
