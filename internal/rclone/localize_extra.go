package rclone

// 本文件把各分类补充表并入主表（localize.go 的 optionLabels / optionHelps）。
// 主表里已有的键不覆盖，保证原有常用协议的中文文案不被改动。
var (
	extraLabelTables = []map[string]string{
		commonExtraLabels,
		storageExtraLabelsA,
		storageExtraLabelsB,
		cloudExtraLabelsA,
		cloudExtraLabelsB,
		cryptoExtraLabels,
	}
	extraHelpTables = []map[string]string{
		commonExtraHelps,
		storageExtraHelpsA,
		storageExtraHelpsB,
		cloudExtraHelpsA,
		cloudExtraHelpsB,
		cryptoExtraHelps,
	}
)

func init() {
	for _, table := range extraLabelTables {
		for key, value := range table {
			if _, ok := optionLabels[key]; !ok {
				optionLabels[key] = value
			}
		}
	}
	for _, table := range extraHelpTables {
		for key, value := range table {
			if _, ok := optionHelps[key]; !ok {
				optionHelps[key] = value
			}
		}
	}
}
