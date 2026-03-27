// Skill Manager for PicoClaw
// Loads and manages skills from OpenClaw-style SKILL.md files

package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Skill represents an OpenClaw-compatible skill
type Skill struct {
	Name        string
	Description string
	Category    string
	Location    string
	Commands    []string
	Tools       []string
	Examples    []string
	Enabled     bool
}

// SkillLoader loads skills from directories
type SkillLoader struct {
	skillsDir  string
	skills    map[string]*Skill
	skillDirs map[string]string // name -> path
}

// NewSkillLoader creates a new skill loader
func NewSkillLoader(skillsDir string) *SkillLoader {
	return &SkillLoader{
		skillsDir:  skillsDir,
		skills:     make(map[string]*Skill),
		skillDirs: make(map[string]string),
	}
}

// LoadAll loads all skills from the skills directory
func (sl *SkillLoader) LoadAll() error {
	// Create skills directory if it doesn't exist
	if err := os.MkdirAll(sl.skillsDir, 0755); err != nil {
		return fmt.Errorf("failed to create skills directory: %v", err)
	}

	// Scan for skill directories
	entries, err := os.ReadDir(sl.skillsDir)
	if err != nil {
		return fmt.Errorf("failed to read skills directory: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillPath := filepath.Join(sl.skillsDir, entry.Name())
		skill, err := sl.loadSkill(entry.Name(), skillPath)
		if err != nil {
			fmt.Printf("Warning: failed to load skill %s: %v\n", entry.Name(), err)
			continue
		}

		sl.skills[skill.Name] = skill
		sl.skillDirs[skill.Name] = skillPath
	}

	fmt.Printf("Loaded %d skills\n", len(sl.skills))
	return nil
}

// loadSkill loads a single skill from a directory
func (sl *SkillLoader) loadSkill(name, path string) (*Skill, error) {
	// Look for SKILL.md
	skillPath := filepath.Join(path, "SKILL.md")
	if _, err := os.Stat(skillPath); os.IsNotExist(err) {
		// Try lowercase
		skillPathLower := filepath.Join(path, "skill.md")
		if _, err := os.Stat(skillPathLower); err == nil {
			skillPath = skillPathLower
		} else {
			return nil, fmt.Errorf("no SKILL.md found")
		}
	}

	// Read the skill file
	data, err := os.ReadFile(skillPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read skill file: %v", err)
	}

	// Parse the skill
	skill := sl.parseSkill(string(data), name)
	skill.Location = path

	return skill, nil
}

// parseSkill parses skill content from markdown
func (sl *SkillLoader) parseSkill(content, name string) *Skill {
	skill := &Skill{
		Name:     name,
		Enabled:  true,
		Commands: []string{},
		Tools:    []string{},
		Examples: []string{},
	}

	lines := strings.Split(content, "\n")
	inSection := ""

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Detect section headers
		if strings.HasPrefix(line, "# ") {
			section := strings.TrimPrefix(line, "# ")
			section = strings.ToLower(section)
			switch {
			case strings.Contains(section, "description"):
				inSection = "description"
			case strings.Contains(section, "commands"):
				inSection = "commands"
			case strings.Contains(section, "tools"):
				inSection = "tools"
			case strings.Contains(section, "example"):
				inSection = "examples"
			case strings.Contains(section, "category"):
				inSection = "category"
			default:
				inSection = ""
			}
			continue
		}

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "<!--") {
			continue
		}

		// Parse content based on section
		switch inSection {
		case "description":
			if skill.Description == "" {
				skill.Description = line
			} else {
				skill.Description += " " + line
			}
		case "commands":
			// Remove common prefixes
			cmd := strings.TrimPrefix(line, "- ")
			cmd = strings.TrimPrefix(line, "* ")
			cmd = strings.TrimSpace(cmd)
			if cmd != "" && !strings.HasPrefix(cmd, "[") {
				skill.Commands = append(skill.Commands, cmd)
			}
		case "tools":
			tool := strings.TrimPrefix(line, "- ")
			tool = strings.TrimPrefix(line, "* ")
			tool = strings.TrimSpace(tool)
			if tool != "" {
				skill.Tools = append(skill.Tools, tool)
			}
		case "examples":
			example := strings.TrimPrefix(line, "- ")
			example = strings.TrimPrefix(line, "* ")
			example = strings.TrimSpace(example)
			if example != "" {
				skill.Examples = append(skill.Examples, example)
			}
		case "category":
			if skill.Category == "" {
				skill.Category = strings.TrimSpace(line)
			}
		}
	}

	// Default category
	if skill.Category == "" {
		skill.Category = "general"
	}

	return skill
}

// GetSkill returns a skill by name
func (sl *SkillLoader) GetSkill(name string) (*Skill, error) {
	skill, exists := sl.skills[name]
	if !exists {
		return nil, fmt.Errorf("skill %s not found", name)
	}
	return skill, nil
}

// GetSkillsByCategory returns all skills in a category
func (sl *SkillLoader) GetSkillsByCategory(category string) []*Skill {
	var result []*Skill
	for _, skill := range sl.skills {
		if strings.EqualFold(skill.Category, category) {
			result = append(result, skill)
		}
	}
	return result
}

// ListSkills returns all loaded skills
func (sl *SkillLoader) ListSkills() []*Skill {
	skills := make([]*Skill, 0, len(sl.skills))
	for _, skill := range sl.skills {
		skills = append(skills, skill)
	}
	return skills
}

// EnableSkill enables a skill
func (sl *SkillLoader) EnableSkill(name string) error {
	skill, err := sl.GetSkill(name)
	if err != nil {
		return err
	}
	skill.Enabled = true
	return nil
}

// DisableSkill disables a skill
func (sl *SkillLoader) DisableSkill(name string) error {
	skill, err := sl.GetSkill(name)
	if err != nil {
		return err
	}
	skill.Enabled = false
	return nil
}

// FindSkillByCommand finds a skill that matches a command
func (sl *SkillLoader) FindSkillByCommand(cmd string) *Skill {
	cmdLower := strings.ToLower(cmd)
	for _, skill := range sl.skills {
		if !skill.Enabled {
			continue
		}
		for _, skillCmd := range skill.Commands {
			if strings.Contains(cmdLower, strings.ToLower(skillCmd)) {
				return skill
			}
		}
	}
	return nil
}

// GetSkillPath returns the path to a skill's directory
func (sl *SkillLoader) GetSkillPath(name string) string {
	return sl.skillDirs[name]
}

// SkillExists checks if a skill exists
func (sl *SkillLoader) SkillExists(name string) bool {
	_, exists := sl.skills[name]
	return exists
}

// Count returns the number of loaded skills
func (sl *SkillLoader) Count() int {
	return len(sl.skills)
}