package rclone

import (
	"regexp"
	"testing"
)

// commonProtocols 是重点核对的常用协议（其余类型由全量守卫统一覆盖）。
var commonProtocols = []string{"smb", "webdav", "ftp", "sftp", "http"}

// allowEnglishLabel 是允许保留英文的字段标签：官方凭据名与协议专有名词，
// 硬翻成中文反而看不懂（与产品约定一致）。
var allowEnglishLabel = map[string]bool{
	"access_key_id":     true,
	"secret_access_key": true,
	"ibm_api_key":       true,
	"api_key":           true,
	"client_id":         true,
	"user_agent":        true,
	"apple_id":          true,
	"doi":               true,
}

var hanPattern = regexp.MustCompile(`\p{Han}`)

// 全部连接类型的界面字段都必须有中文标签与中文说明。
// 漏翻时本测试失败并列出「类型 / 字段」清单；rclone 升级带进新字段也会在此暴露。
func TestAllBackendFieldsLocalized(t *testing.T) {
	var missingLabel, missingHelp []string
	for _, group := range Catalog() {
		for _, item := range group.Types {
			fields, err := Fields(item.Type)
			if err != nil {
				t.Fatalf("Fields(%s): %v", item.Type, err)
			}
			for _, f := range fields {
				if _, ok := optionLabels[f.Key]; !ok && !allowEnglishLabel[f.Key] {
					missingLabel = append(missingLabel, item.Type+"/"+f.Key)
				}
				if f.Help == "" {
					continue
				}
				if _, ok := optionHelps[f.Key]; !ok {
					missingHelp = append(missingHelp, item.Type+"/"+f.Key)
				}
			}
		}
	}
	if len(missingLabel) > 0 {
		t.Errorf("缺少中文标签的字段（%d 个）:\n%v", len(missingLabel), missingLabel)
	}
	if len(missingHelp) > 0 {
		t.Errorf("缺少中文说明的字段（%d 个）:\n%v", len(missingHelp), missingHelp)
	}
}

// 落地的界面文案里不应再出现纯英文标签（允许清单除外）。
func TestNoEnglishLabelsInUI(t *testing.T) {
	for _, group := range Catalog() {
		for _, item := range group.Types {
			fields, err := Fields(item.Type)
			if err != nil {
				continue
			}
			for _, f := range fields {
				if allowEnglishLabel[f.Key] || hanPattern.MatchString(f.Label) {
					continue
				}
				t.Errorf("%s 的字段 %s 标签仍是英文: %q", item.Type, f.Key, f.Label)
			}
			for _, f := range fields {
				if f.Help == "" || hanPattern.MatchString(f.Help) {
					continue
				}
				t.Errorf("%s 的字段 %s 说明仍是英文: %q", item.Type, f.Key, f.Help)
			}
		}
	}
}

// 常用协议的类型描述必须是中文（未收录的类型保留英文原文为合法降级）。
func TestCommonProtocolDescriptionsLocalized(t *testing.T) {
	for _, typ := range commonProtocols {
		if desc, ok := backendDescriptions[typ]; !ok || desc == "" {
			t.Errorf("类型 %s 缺少中文描述", typ)
		}
	}
}

// 补充表之间不应重复登记同一个字段（重复说明维护时把条目放错了文件，
// 后并入的一份会被静默忽略，等于白写）。
func TestExtraTablesNoDuplicateKeys(t *testing.T) {
	seen := map[string]bool{}
	dup := func(kind string, table []map[string]string) {
		seen = map[string]bool{}
		for _, m := range table {
			for key := range m {
				if seen[key] {
					t.Errorf("%s 的字段 %s 在补充表里重复登记", kind, key)
				}
				seen[key] = true
			}
		}
	}
	dup("标签", extraLabelTables)
	dup("说明", extraHelpTables)
}

// 抽查锚定：防止映射表被误清空或 key 打错仍通过集合检查。
func TestLocalizedSpotChecks(t *testing.T) {
	if got := optionLabel("host"); got != "主机地址" {
		t.Errorf("optionLabel(host) = %q, want 主机地址", got)
	}
	if got := optionHelp("idle_timeout", ""); got == "" || got == "fallback" {
		t.Errorf("optionHelp(idle_timeout) = %q, want 中文说明", got)
	}
	// 兜底：未收录的 key 蛇形转标题，不返回空
	if got := optionLabel("some_new_option"); got != "Some New Option" {
		t.Errorf("兜底标题 = %q, want Some New Option", got)
	}
	// 补充表已并入主表
	if got := optionLabel("nounc"); got != "禁用 UNC 长路径" {
		t.Errorf("optionLabel(nounc) = %q, want 禁用 UNC 长路径", got)
	}
	if got := optionLabel("upload_cutoff"); got != "分块上传阈值" {
		t.Errorf("optionLabel(upload_cutoff) = %q, want 分块上传阈值", got)
	}
}
