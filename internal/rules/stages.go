package rules

import "mai_practice/internal/model"

func groupStages(insts []model.Instruction) [][]model.Instruction {
	if len(insts) == 0 {
		return nil
	}
	var stages [][]model.Instruction
	var cur []model.Instruction
	for _, ins := range insts {
		if ins.Name == "FROM" && len(cur) > 0 {
			stages = append(stages, cur)
			cur = nil
		}
		cur = append(cur, ins)
	}
	if len(cur) > 0 {
		stages = append(stages, cur)
	}
	return stages
}

// lastEffectiveUser возвращает последний USER для стадии (пусто значит root по умолчанию).
func lastEffectiveUser(stage []model.Instruction) string {
	var u string
	for _, ins := range stage {
		if ins.Name == "USER" && ins.Args != "" {
			u = ins.Args
		}
	}
	return u
}
