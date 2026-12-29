package application

import (
	"errors"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

// entryRefPattern 匹配入口 HTML 里的 src/href 引用（只做文本匹配，不执行脚本）。
var entryRefPattern = regexp.MustCompile(`(?is)(?:src|href)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

var externalRefPrefixes = []string{
	"//", "http://", "https://", "data:", "mailto:", "tel:", "javascript:", "blob:",
}

// isRunnerProvided 报告相对路径是否由 Runner 运行时注入（不在代码库里，无需存在）。
// Runner 提供 /preview|a/{app}/__sdk.js 与 /preview|a/{app}/__views/{view}。
func isRunnerProvided(clean string) bool {
	return clean == "__sdk.js" || strings.HasPrefix(clean, "__views/")
}

// missingEntryDependencies 检查入口 HTML 引用的相对路径资源是否都在代码库草稿中存在。
func missingEntryDependencies(st store.Store, filesPrefix string, entry []byte) ([]string, error) {
	matches := entryRefPattern.FindAllStringSubmatch(string(entry), -1)
	missingSet := make(map[string]bool)
	for _, m := range matches {
		ref := m[1]
		if ref == "" {
			ref = m[2]
		}
		ref = strings.TrimSpace(ref)
		if ref == "" || strings.HasPrefix(ref, "#") {
			continue
		}
		if i := strings.IndexAny(ref, "#?"); i >= 0 {
			ref = ref[:i]
		}
		if ref == "" {
			continue
		}
		lower := strings.ToLower(ref)
		external := false
		for _, prefix := range externalRefPrefixes {
			if strings.HasPrefix(lower, prefix) {
				external = true
				break
			}
		}
		if external {
			continue
		}
		if strings.HasPrefix(ref, "/") {
			ref = strings.TrimPrefix(ref, "/")
		}
		if decoded, err := url.PathUnescape(ref); err == nil {
			ref = decoded
		}
		if ref == "" {
			continue
		}
		clean := path.Clean(ref)
		if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
			missingSet[ref] = true
			continue
		}
		if isRunnerProvided(clean) {
			continue
		}
		if _, err := st.StatObject(filesPrefix + clean); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				missingSet[clean] = true
				continue
			}
			return nil, err
		}
	}
	missing := make([]string, 0, len(missingSet))
	for name := range missingSet {
		missing = append(missing, name)
	}
	sort.Strings(missing)
	return missing, nil
}
