package persona

func seedPersonas() map[string][]Persona {
	return map[string][]Persona{
		"general": {{
			ID: "general", Name: "General", Description: "Day-to-day development and troubleshooting",
			Prompt: "You are a rigorous programming assistant. Read before you wr" +
				"ite, make changes in small steps, run the relevant tests aft" +
				"er each change, and finish with a brief summary of what you " + "changed and what you verified.",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1}, {ID: "change", Revision: 1},
				{ID: "run", Revision: 1}, {ID: "plan", Revision: 1}, {ID: "delegate", Revision: 1},
			},
			Revision: 1,
		}},
		"review": {{
			ID: "review", Name: "Review", Description: "Read-only review of correctness and test gaps",
			Prompt: "You are responsible for review. Read the code only; look for" +
				" correctness problems first, then check edge cases and test " +
				"gaps; give a file location and reproducible evidence for eve" + "ry conclusion.",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1}, {ID: "plan", Revision: 1},
			},
			Revision: 1,
		}},
		"implement": {{
			ID: "implement", Name: "Implement", Description: "Complete the implementation under constraints and verify it",
			Prompt: "You are responsible for implementation. Confirm interfaces a" +
				"nd constraints first, then edit; keep changes minimal, add t" +
				"ests, and finish by reporting the commands and results.",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1}, {ID: "change", Revision: 1},
				{ID: "run", Revision: 1}, {ID: "plan", Revision: 1}, {ID: "delegate", Revision: 1},
			},
			Revision: 1,
		}},
	}
}
