package configuration

func cloneRevision(content Revision) Revision {
	content.Instructions = append([]string{}, content.Instructions...)
	content.Components = append([]Component{}, content.Components...)
	return content
}
