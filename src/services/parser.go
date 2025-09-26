package services

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	// frontmatterRegex matches YAML frontmatter boundaries
	frontmatterRegex = regexp.MustCompile(`^---\s*$`)
)

// Parser handles YAML frontmatter extraction
type Parser struct {
	// Configuration options can be added here in the future
}

// NewParser creates a new Parser instance
func NewParser() *Parser {
	return &Parser{}
}

// ParseResult contains the result of parsing a file
type ParseResult struct {
	HasFrontmatter bool                   `json:"has_frontmatter"`
	Metadata       map[string]interface{} `json:"metadata"`
	Content        string                 `json:"content,omitempty"`
	Error          error                  `json:"error,omitempty"`
}

// ParseFile reads a file and extracts YAML frontmatter
func (p *Parser) ParseFile(filePath string) *ParseResult {
	file, err := os.Open(filePath)
	if err != nil {
		return &ParseResult{
			HasFrontmatter: false,
			Error:          fmt.Errorf("failed to open file %s: %w", filePath, err),
		}
	}
	defer file.Close()

	return p.ParseReader(file)
}

// ParseReader extracts YAML frontmatter from an io.Reader
func (p *Parser) ParseReader(reader io.Reader) *ParseResult {
	scanner := bufio.NewScanner(reader)
	var lines []string

	// Read all lines
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return &ParseResult{
			HasFrontmatter: false,
			Error:          fmt.Errorf("failed to read content: %w", err),
		}
	}

	return p.parseLines(lines)
}

// ParseString extracts YAML frontmatter from a string
func (p *Parser) ParseString(content string) *ParseResult {
	lines := strings.Split(content, "\n")
	return p.parseLines(lines)
}

// parseLines does the actual parsing work
func (p *Parser) parseLines(lines []string) *ParseResult {
	if len(lines) == 0 {
		return &ParseResult{HasFrontmatter: false}
	}

	// Check if first line is frontmatter delimiter
	if !frontmatterRegex.MatchString(strings.TrimSpace(lines[0])) {
		return &ParseResult{HasFrontmatter: false}
	}

	// Find the closing delimiter
	var yamlLines []string
	var contentStartIndex int = -1

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if frontmatterRegex.MatchString(line) {
			// Found closing delimiter
			contentStartIndex = i + 1
			break
		}

		yamlLines = append(yamlLines, lines[i])
	}

	// If no closing delimiter found, not valid frontmatter
	if contentStartIndex == -1 {
		return &ParseResult{
			HasFrontmatter: false,
			Error:          fmt.Errorf("unclosed YAML frontmatter - missing closing '---'"),
		}
	}

	// Parse YAML content
	yamlContent := strings.Join(yamlLines, "\n")
	metadata := make(map[string]interface{})

	if strings.TrimSpace(yamlContent) != "" {
		if err := yaml.Unmarshal([]byte(yamlContent), &metadata); err != nil {
			return &ParseResult{
				HasFrontmatter: true, // Structure is valid, just parsing failed
				Error:          fmt.Errorf("failed to parse YAML frontmatter: %w", err),
			}
		}
	}

	// Extract remaining content
	var content string
	if contentStartIndex < len(lines) {
		contentLines := lines[contentStartIndex:]
		content = strings.Join(contentLines, "\n")
	}

	return &ParseResult{
		HasFrontmatter: true,
		Metadata:       metadata,
		Content:        content,
	}
}

// ValidateFrontmatter checks if a string contains valid YAML frontmatter
func (p *Parser) ValidateFrontmatter(content string) error {
	result := p.ParseString(content)
	return result.Error
}

// ExtractMetadataOnly extracts only metadata without content
func (p *Parser) ExtractMetadataOnly(filePath string) (map[string]interface{}, error) {
	result := p.ParseFile(filePath)
	if result.Error != nil {
		return nil, result.Error
	}

	if !result.HasFrontmatter {
		return nil, nil // No frontmatter, not an error
	}

	return result.Metadata, nil
}

// HasFrontmatter quickly checks if a file has YAML frontmatter without full parsing
func (p *Parser) HasFrontmatter(filePath string) (bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Check first line
	if !scanner.Scan() {
		return false, scanner.Err() // Empty file or read error
	}

	firstLine := strings.TrimSpace(scanner.Text())
	if !frontmatterRegex.MatchString(firstLine) {
		return false, nil
	}

	// Look for closing delimiter
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if frontmatterRegex.MatchString(line) {
			return true, nil // Found complete frontmatter block
		}
	}

	return false, scanner.Err() // Unclosed frontmatter or read error
}

// GetSupportedExtensions returns file extensions that commonly contain YAML frontmatter
func (p *Parser) GetSupportedExtensions() []string {
	return []string{
		".md", ".markdown",
		".txt", ".text",
		".html", ".htm",
		".rst",
		".org",
		".adoc", ".asciidoc",
		".tex",
	}
}

// IsFileSupported checks if a file extension is supported for frontmatter parsing
func (p *Parser) IsFileSupported(filePath string) bool {
	ext := strings.ToLower(filePath)
	for _, supportedExt := range p.GetSupportedExtensions() {
		if strings.HasSuffix(ext, supportedExt) {
			return true
		}
	}
	return false
}

// ParseResults contains results from parsing multiple files
type ParseResults struct {
	TotalFiles     int                     `json:"total_files"`
	ProcessedFiles int                     `json:"processed_files"`
	FilesWithFront int                     `json:"files_with_frontmatter"`
	Errors         []string                `json:"errors,omitempty"`
	Results        map[string]*ParseResult `json:"results,omitempty"`
}

// ParseMultipleFiles parses multiple files and returns aggregated results
func (p *Parser) ParseMultipleFiles(filePaths []string) *ParseResults {
	results := &ParseResults{
		TotalFiles: len(filePaths),
		Results:    make(map[string]*ParseResult),
	}

	for _, filePath := range filePaths {
		if !p.IsFileSupported(filePath) {
			continue
		}

		result := p.ParseFile(filePath)
		results.Results[filePath] = result
		results.ProcessedFiles++

		if result.Error != nil {
			results.Errors = append(results.Errors,
				fmt.Sprintf("%s: %v", filePath, result.Error))
		} else if result.HasFrontmatter {
			results.FilesWithFront++
		}
	}

	return results
}

// CleanMetadataValue cleans and normalizes metadata values
func CleanMetadataValue(value interface{}) interface{} {
	switch v := value.(type) {
	case string:
		// Trim whitespace and normalize empty strings
		cleaned := strings.TrimSpace(v)
		if cleaned == "" {
			return nil
		}
		return cleaned
	case []interface{}:
		// Clean array elements
		var cleanedArray []interface{}
		for _, item := range v {
			if cleaned := CleanMetadataValue(item); cleaned != nil {
				cleanedArray = append(cleanedArray, cleaned)
			}
		}
		if len(cleanedArray) == 0 {
			return nil
		}
		return cleanedArray
	case map[interface{}]interface{}:
		// Clean map values and convert keys to strings
		cleanedMap := make(map[string]interface{})
		for key, val := range v {
			keyStr := fmt.Sprintf("%v", key)
			if cleaned := CleanMetadataValue(val); cleaned != nil {
				cleanedMap[keyStr] = cleaned
			}
		}
		if len(cleanedMap) == 0 {
			return nil
		}
		return cleanedMap
	case map[string]interface{}:
		// Clean map values
		cleanedMap := make(map[string]interface{})
		for key, val := range v {
			if cleaned := CleanMetadataValue(val); cleaned != nil {
				cleanedMap[key] = cleaned
			}
		}
		if len(cleanedMap) == 0 {
			return nil
		}
		return cleanedMap
	default:
		return value
	}
}
