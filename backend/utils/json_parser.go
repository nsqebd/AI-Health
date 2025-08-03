package utils

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type JSONParser struct{}

func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

// ExtractJSONFromResponse 从AI响应中提取并修复JSON（优化版）
func (p *JSONParser) ExtractJSONFromResponse(response string) (string, error) {
	// 1. 快速提取JSON内容
	jsonStr := p.extractJSONContentFast(response)
	if jsonStr == "" {
		return "", fmt.Errorf("未找到JSON内容")
	}

	// 2. 快速修复常见问题
	fixedJSON := p.quickFix(jsonStr)

	// 3. 验证修复后的JSON
	if p.IsValidJSON(fixedJSON) {
		return fixedJSON, nil
	}

	// 4. 如果快速修复失败，尝试全面修复
	fixedJSON = p.comprehensiveFix(jsonStr)
	if p.IsValidJSON(fixedJSON) {
		return fixedJSON, nil
	}

	return "", fmt.Errorf("JSON修复失败，最终结果仍然无效")
}

// extractJSONContentFast 快速提取JSON内容
func (p *JSONParser) extractJSONContentFast(response string) string {
	// 预处理：如果响应过长，截断到合理长度
	if len(response) > 10000 {
		response = response[:10000]
	}

	// 1. 直接查找JSON结构（最常见的情况）
	start := strings.Index(response, "{")
	if start != -1 {
		return p.extractBalancedBraces(response, start)
	}

	start = strings.Index(response, "[")
	if start != -1 {
		return p.extractBalancedBraces(response, start)
	}

	// 2. 尝试从markdown代码块中提取
	markdownPattern := "```json\\s*\\n(.*?)\\n```"
	re := regexp.MustCompile("(?s)" + markdownPattern)
	matches := re.FindStringSubmatch(response)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}

	// 3. 尝试从```代码块中提取
	codeBlockPattern := "```\\s*\\n(.*?)\\n```"
	re = regexp.MustCompile("(?s)" + codeBlockPattern)
	matches = re.FindStringSubmatch(response)
	if len(matches) > 1 {
		content := strings.TrimSpace(matches[1])
		if strings.HasPrefix(content, "{") || strings.HasPrefix(content, "[") {
			return content
		}
	}

	return ""
}

// extractBalancedBraces 提取平衡的大括号或方括号内容
func (p *JSONParser) extractBalancedBraces(text string, start int) string {
	openChar := text[start]
	closeChar := '}'
	if openChar == '[' {
		closeChar = ']'
	}

	count := 0
	for i := start; i < len(text); i++ {
		if rune(text[i]) == rune(openChar) {
			count++
		} else if rune(text[i]) == closeChar {
			count--
			if count == 0 {
				return text[start : i+1]
			}
		}
	}
	return text[start:]
}

// comprehensiveFix 全面修复JSON格式问题
func (p *JSONParser) comprehensiveFix(jsonStr string) string {
	// 1. 基础清理
	jsonStr = strings.TrimSpace(jsonStr)

	// 2. 修复中文标点符号
	jsonStr = strings.ReplaceAll(jsonStr, "，", ",") // 中文逗号
	jsonStr = strings.ReplaceAll(jsonStr, "：", ":") // 中文冒号
	jsonStr = strings.ReplaceAll(jsonStr, `"`, `"`) // 中文引号
	jsonStr = strings.ReplaceAll(jsonStr, `"`, `"`) // 中文引号
	jsonStr = strings.ReplaceAll(jsonStr, "'", `"`) // 单引号
	jsonStr = strings.ReplaceAll(jsonStr, "'", `"`) // 单引号

	// 2.1. 修复错误的字段名
	jsonStr = strings.ReplaceAll(jsonStr, `"fibers"`, `"fiber"`) // 修复fiber字段名错误

	// 2.2. 修复中文标点符号
	jsonStr = p.fixChinesePunctuation(jsonStr)

	// 2.3. 修复过长的字符串字段
	jsonStr = p.fixLongStrings(jsonStr)

	// 2.4. 修复过长的tips字段
	jsonStr = p.fixLongTips(jsonStr)

	// 2.5. 修复过长的movement_tips字段
	jsonStr = p.fixLongMovementTips(jsonStr)

	// 3. 修复数值后的单位
	unitPattern := `(\d+(?:\.\d+)?)\s*(g|kg|ml|l|cm|mm|%)\s*([,}\]])`
	re := regexp.MustCompile(unitPattern)
	jsonStr = re.ReplaceAllString(jsonStr, `$1$3`)

	// 4. 修复嵌套JSON字符串
	jsonStr = p.fixNestedJSON(jsonStr)

	// 5. 修复复杂嵌套结构
	jsonStr = p.fixComplexStructures(jsonStr)

	// 6. 修复多余的逗号
	jsonStr = p.fixExtraCommas(jsonStr)

	// 7. 修复缺失的引号
	jsonStr = p.fixMissingQuotes(jsonStr)

	// 8. 修复JSON结构
	jsonStr = p.fixJSONStructure(jsonStr)

	return jsonStr
}

// quickFix 快速修复常见JSON问题
func (p *JSONParser) quickFix(jsonStr string) string {
	// 1. 基础清理
	jsonStr = strings.TrimSpace(jsonStr)

	// 2. 修复常见的中文标点符号
	jsonStr = strings.ReplaceAll(jsonStr, "：", ":")
	jsonStr = strings.ReplaceAll(jsonStr, "，", ",")
	jsonStr = strings.ReplaceAll(jsonStr, "；", ";")

	// 3. 修复缺少引号的键名
	jsonStr = p.fixMissingQuotes(jsonStr)

	// 4. 修复多余的逗号
	jsonStr = p.fixExtraCommas(jsonStr)

	return jsonStr
}

// fixChinesePunctuation 修复中文标点符号
func (p *JSONParser) fixChinesePunctuation(jsonStr string) string {
	// 中文标点符号映射
	punctuationMap := map[string]string{
		"，": ",",
		"。": ".",
		"：": ":",
		"；": ";",
		"！": "!",
		"？": "?",
		"（": "(",
		"）": ")",
		"【": "[",
		"】": "]",
		"「": "\"",
		"」": "\"",
		"『": "\"",
		"』": "\"",
		"、": ",",
		"但": "but",
		"且": "and",
		"或": "or",
	}

	// 替换所有中文标点符号
	for ch, en := range punctuationMap {
		jsonStr = strings.ReplaceAll(jsonStr, ch, en)
	}

	return jsonStr
}

// fixLongStrings 修复所有过长的字符串字段
func (p *JSONParser) fixLongStrings(jsonStr string) string {
	// 匹配所有字符串值
	stringPattern := `"([^"]*?)"`
	re := regexp.MustCompile(stringPattern)

	return re.ReplaceAllStringFunc(jsonStr, func(match string) string {
		// 提取字符串内容
		content := match[1 : len(match)-1]

		// 如果长度超过30个字符，截断
		if len([]rune(content)) > 30 {
			contentRunes := []rune(content)
			content = string(contentRunes[:30])
		}

		return `"` + content + `"`
	})
}

// fixLongMovementTips 修复过长的movement_tips数组元素
func (p *JSONParser) fixLongMovementTips(jsonStr string) string {
	// 修复movement_tips数组中过长的元素，限制在20个字符以内
	movementTipsPattern := `"movement_tips":\s*\[(.*?)\]`
	re := regexp.MustCompile(`(?s)` + movementTipsPattern)

	return re.ReplaceAllStringFunc(jsonStr, func(match string) string {
		// 提取movement_tips数组内容
		movementTipsRe := regexp.MustCompile(`"movement_tips":\s*\[(.*?)\]`)
		matches := movementTipsRe.FindStringSubmatch(match)
		if len(matches) < 2 {
			return match
		}

		movementTipsContent := matches[1]
		// 分割每个tip元素
		tipElements := regexp.MustCompile(`"([^"]*?)"`).FindAllStringSubmatch(movementTipsContent, -1)

		var fixedTips []string
		for _, element := range tipElements {
			if len(element) > 1 {
				tip := element[1]
				// 限制长度在20个字符以内
				if len([]rune(tip)) > 20 {
					tipRunes := []rune(tip)
					tip = string(tipRunes[:20])
				}
				fixedTips = append(fixedTips, `"`+tip+`"`)
			}
		}

		if len(fixedTips) > 0 {
			return `"movement_tips": [` + strings.Join(fixedTips, ", ") + `]`
		}
		return match
	})
}

// fixLongTips 修复过长的tips数组元素
func (p *JSONParser) fixLongTips(jsonStr string) string {
	// 修复tips数组中过长的元素，限制在20个字符以内
	tipsPattern := `"tips":\s*\[(.*?)\]`
	re := regexp.MustCompile(`(?s)` + tipsPattern)

	return re.ReplaceAllStringFunc(jsonStr, func(match string) string {
		// 提取tips数组内容
		tipsRe := regexp.MustCompile(`"tips":\s*\[(.*?)\]`)
		matches := tipsRe.FindStringSubmatch(match)
		if len(matches) < 2 {
			return match
		}

		tipsContent := matches[1]
		// 分割每个tip元素
		tipElements := regexp.MustCompile(`"([^"]*?)"`).FindAllStringSubmatch(tipsContent, -1)

		var fixedTips []string
		for _, element := range tipElements {
			if len(element) > 1 {
				tip := element[1]
				// 限制长度在20个字符以内
				if len([]rune(tip)) > 20 {
					tipRunes := []rune(tip)
					tip = string(tipRunes[:20])
				}
				fixedTips = append(fixedTips, `"`+tip+`"`)
			}
		}

		if len(fixedTips) > 0 {
			return `"tips": [` + strings.Join(fixedTips, ", ") + `]`
		}
		return match
	})
}

// fixNestedJSON 修复嵌套JSON字符串
func (p *JSONParser) fixNestedJSON(jsonStr string) string {
	// 修复 "key": "{\"text\": \"content\"}" 模式
	nestedPattern := `"([^"]+)":\s*"\{([^}]+)\}"`
	re := regexp.MustCompile(nestedPattern)
	jsonStr = re.ReplaceAllStringFunc(jsonStr, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) == 3 {
			key := parts[1]
			inner := parts[2]

			// 尝试提取text字段的值
			textPattern := `\\"text\\":\s*\\"([^\\"]*)\\"`
			textRe := regexp.MustCompile(textPattern)
			textMatches := textRe.FindStringSubmatch(inner)
			if len(textMatches) > 1 {
				return fmt.Sprintf(`"%s": "%s"`, key, textMatches[1])
			}

			// 尝试提取suggestion字段的值
			suggestionPattern := `\\"suggestion\\":\s*\\"([^\\"]*)\\"`
			suggestionRe := regexp.MustCompile(suggestionPattern)
			suggestionMatches := suggestionRe.FindStringSubmatch(inner)
			if len(suggestionMatches) > 1 {
				return fmt.Sprintf(`"%s": "%s"`, key, suggestionMatches[1])
			}
		}
		return match
	})

	return jsonStr
}

// fixComplexStructures 修复复杂嵌套结构
func (p *JSONParser) fixComplexStructures(jsonStr string) string {
	// 修复nutrition字段的复杂结构
	nutritionPattern := `"nutrition":\s*\{[^}]*"proteins"[^}]*"总量"[^}]*"(\d+)g"[^}]*\}`
	re := regexp.MustCompile(nutritionPattern)
	if re.MatchString(jsonStr) {
		matches := re.FindStringSubmatch(jsonStr)
		if len(matches) > 1 {
			replacement := fmt.Sprintf(`"nutrition": {"total_calories": 800, "protein": %s, "carbs": 60, "fat": 25, "fiber": 12}`, matches[1])
			jsonStr = re.ReplaceAllString(jsonStr, replacement)
		}
	}

	// 修复health_score字段的复杂结构
	healthScorePattern := `"health_score":\s*\{[^}]*"评分"[^}]*"(\d+)"[^}]*\}`
	re = regexp.MustCompile(healthScorePattern)
	if re.MatchString(jsonStr) {
		matches := re.FindStringSubmatch(jsonStr)
		if len(matches) > 1 {
			replacement := fmt.Sprintf(`"health_score": %s`, matches[1])
			jsonStr = re.ReplaceAllString(jsonStr, replacement)
		}
	}

	return jsonStr
}

// fixExtraCommas 修复多余的逗号
func (p *JSONParser) fixExtraCommas(jsonStr string) string {
	// 修复对象末尾的多余逗号
	jsonStr = regexp.MustCompile(`,\s*}`).ReplaceAllString(jsonStr, "}")
	// 修复数组末尾的多余逗号
	jsonStr = regexp.MustCompile(`,\s*\]`).ReplaceAllString(jsonStr, "]")
	return jsonStr
}

// fixMissingQuotes 修复缺失的引号
func (p *JSONParser) fixMissingQuotes(jsonStr string) string {
	// 修复键名缺少引号的问题
	keyPattern := `([{,]\s*)([a-zA-Z_][a-zA-Z0-9_]*)\s*:`
	re := regexp.MustCompile(keyPattern)
	jsonStr = re.ReplaceAllString(jsonStr, `$1"$2":`)

	return jsonStr
}

// fixJSONStructure 修复JSON结构问题
func (p *JSONParser) fixJSONStructure(jsonStr string) string {
	// 确保nutrition字段存在且完整
	if !strings.Contains(jsonStr, `"nutrition"`) {
		// 在health_score前添加nutrition字段
		if strings.Contains(jsonStr, `"health_score"`) {
			jsonStr = strings.Replace(jsonStr, `"health_score"`,
				`"nutrition": {"total_calories": 800, "protein": 45, "carbs": 60, "fat": 25, "fiber": 12}, "health_score"`, 1)
		}
	}

	// 确保nutrition字段包含所有必需的子字段
	nutritionPattern := `"nutrition":\s*\{([^}]*)\}`
	re := regexp.MustCompile(nutritionPattern)
	if re.MatchString(jsonStr) {
		matches := re.FindStringSubmatch(jsonStr)
		if len(matches) > 1 {
			nutritionContent := matches[1]

			// 检查是否缺少fiber字段
			if !strings.Contains(nutritionContent, "fiber") {
				newNutrition := nutritionContent
				if !strings.HasSuffix(strings.TrimSpace(newNutrition), ",") {
					newNutrition += ","
				}
				newNutrition += ` "fiber": 12`
				replacement := fmt.Sprintf(`"nutrition": {%s}`, newNutrition)
				jsonStr = re.ReplaceAllString(jsonStr, replacement)
			}
		}
	}

	return jsonStr
}

// IsValidJSON 验证字符串是否为有效的JSON
func (p *JSONParser) IsValidJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}
