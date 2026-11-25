package persona

func (c *Catalog) seed() {
	c.skills = seedSkills()
	c.personas = seedPersonas()
}

func seedSkills() map[string][]Skill {
	return map[string][]Skill{
		"explore": {{
			ID: "explore", Name: "Explore", Description: "Read code and context first",
			Instructions: "Use read tools to see the current state first; establish fac" +
				"ts before drawing conclusions; do not edit on guesses.",
			Tools: []string{"read"}, Revision: 1,
		}},
		"change": {{
			ID: "change", Name: "Change", Description: "Make small, complete code changes",
			Instructions: "Keep changes small and complete; after editing, check call s" +
				"ites and tests, and leave no half-finished work.",
			Tools: []string{"read", "write", "edit"}, Revision: 1,
		}},
		"run": {{
			ID: "run", Name: "Run", Description: "Run commands and verify results",
			Instructions: "Run the necessary commands to verify changes; commands must " +
				"be reproducible, and on failure read the error before retryi" + "ng.",
			Tools: []string{"bash"}, Revision: 1,
		}},
		"plan": {{
			ID: "plan", Name: "Plan", Description: "Break down and track todos",
			Instructions: "Break the work into checkable steps, update the todo list as" +
				" work progresses, and do not skip the wrap-up.",
			Tools: []string{"todo"}, Revision: 1,
		}},
		"delegate": {{
			ID: "delegate", Name: "Delegate", Description: "Hand off independent subtasks",
			Instructions: "Independent subtasks can be delegated in parallel; give clea" +
				"r inputs, constraints, and acceptance criteria.",
			Tools: []string{"subagent"}, Revision: 1,
		}},
	}
}
