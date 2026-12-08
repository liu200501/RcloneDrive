package rclone

// 本文件是「常用协议」补充表：本地磁盘、内存存储等后端的进阶字段。
// 主表（localize.go）里已有的键不会被覆盖，见 localize_extra.go 的 init。

// commonExtraLabels 是常用协议补充表的中文字段名。
var commonExtraLabels = map[string]string{
	"case_sensitive": "强制大小写敏感",
	"copy_links": "跟随符号链接",
	"discard": "丢弃所有写入",
	"fatal_if_no_space": "空间不足即中止",
	"links": "符号链接转文件",
	"metadata_restore_special_bits": "恢复特殊权限位",
	"no_check_updated": "不校验上传中改动",
	"no_clone": "禁用写时复制",
	"no_preallocate": "不预留磁盘空间",
	"no_set_modtime": "不设置修改时间",
	"no_sparse": "不使用稀疏文件",
	"nounc": "禁用 UNC 长路径",
	"one_file_system": "不跨文件系统",
	"skip_specials": "忽略特殊文件提示",
	"time_type": "返回的时间类型",
	"unicode_normalization": "Unicode 规范化",
	"zero_size_links": "链接按 0 字节读取",
}

// commonExtraHelps 是常用协议补充表的中文说明（要点式，适配 tooltip 长度）。
var commonExtraHelps = map[string]string{
	"case_sensitive": "强制让文件系统按大小写敏感处理；本地磁盘默认按平台特性自动判断。",
	"copy_links": "复制符号链接指向的真实文件内容，而不是链接本身。",
	"discard": "开启后所有写入都被丢弃、读取直接报错，只用于测试。",
	"fatal_if_no_space": "传输时一旦磁盘写满就立即中止任务，而不是重试或跳过。",
	"links": "把符号链接存成 .rclonelink 文本文件，读取时再还原成链接（本地磁盘用）。",
	"metadata_restore_special_bits": "还原 setuid、setgid、sticky 这三位特殊权限，备份恢复场景才需要。",
	"no_check_updated": "上传前不校验文件是否被改动；可提速，但可能传上去一个正在写入的文件。",
	"no_clone": "本地之间复制时不做 reflink 克隆，改为真实复制一份，占用更多空间。",
	"no_preallocate": "传输前不预先占用磁盘空间，避免磁盘将满时误报空间不足。",
	"no_set_modtime": "上传完成后不写回修改时间，服务器不允许改时间时开启。",
	"no_sparse": "多线程下载时不生成稀疏文件，可避免部分工具误判文件大小。",
	"nounc": "Windows 上不把路径转成长路径形式，个别老程序只认普通路径时使用。",
	"one_file_system": "只处理同一分区内的文件，不跨越挂载点；仅 Unix/macOS 有效。",
	"skip_specials": "跳过管道、套接字、设备文件时不再弹出警告。",
	"time_type": "指定使用修改时间、访问时间还是创建时间；一般保持 mtime。",
	"unicode_normalization": "把文件名统一成 NFC 形式，避免 macOS 与 Windows 之间出现同名却复制失败。",
	"zero_size_links": "读取时按 0 字节对待并实际读取内容；已废弃，不建议改动。",
}
