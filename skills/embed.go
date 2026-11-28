package skills

import _ "embed"

// Nacosctl 是安装命令使用的内置 Skill 内容。
//
//go:embed nacosctl/SKILL.md
var Nacosctl []byte
