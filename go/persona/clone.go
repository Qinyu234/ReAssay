package persona

func cloneSkill(skill Skill) Skill {
	skill.Tools = append([]string(nil), skill.Tools...)
	return skill
}

func cloneSkills(values []Skill) []Skill {
	out := make([]Skill, len(values))
	for index, value := range values {
		out[index] = cloneSkill(value)
	}
	return out
}

func clonePersona(value Persona) Persona {
	value.Skills = append([]SkillRef(nil), value.Skills...)
	return value
}

func clonePersonas(values []Persona) []Persona {
	out := make([]Persona, len(values))
	for index, value := range values {
		out[index] = clonePersona(value)
	}
	return out
}
