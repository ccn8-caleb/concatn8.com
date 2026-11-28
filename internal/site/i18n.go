package site

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

// ui holds the interface strings that live in templates and build.go rather
// than in content/. English strings are their own keys; every language other
// than English must translate every key it's asked for, or the build fails.
var ui = map[string]map[string]string{
	"ja": {
		// Header, footer, navigation
		"Skip to content":               "本文へ移動",
		"Main":                          "メイン",
		"concatn8 home":                 "concatn8 ホーム",
		"Dark theme":                    "ダークテーマ",
		"Toggle dark theme":             "ダークテーマの切り替え",
		"Language":                      "言語",
		"Cloud":                         "クラウド",
		"Projects":                      "プロジェクト",
		"Roadmap":                       "ロードマップ",
		"Notes":                         "ノート",
		"Feed":                          "フィード",
		"Static site generated with Go": "Go で生成した静的サイト",
		"source":                        "ソース",
		"built":                         "ビルド",
		"This page is in English.":      "このページは英語のみです。",

		// Home
		"See my cloud work": "クラウドの仕事を見る",
		"At a glance":       "概要",
		"Selected work":     "主な制作物",
		"All projects →":    "すべてのプロジェクト →",
		"Right now":         "いま取り組んでいること",
		"Roadmap →":         "ロードマップ →",
		"Latest notes":      "最新のノート",
		"All notes →":       "すべてのノート →",

		// Cloud
		"Cloud & platform work":   "クラウド・プラットフォームの仕事",
		"Certifications":          "資格",
		"previously held":         "過去に取得",
		"Professional experience": "職務経歴",
		"Services":                "サービス",
		"Tooling":                 "ツール",
		"In public":               "公開中のプロジェクト",
		"Infrastructure projects you can read the code for, or will be able to soon.": "コードを読める（または近日公開予定の）インフラ系プロジェクトです。",
		"Skills": "スキル",

		// Projects
		"Updated":                    "更新",
		"Open %s":                    "%s を開く",
		"Source on GitHub":           "GitHub のソース",
		"Why I built it":             "作った理由",
		"Stack":                      "技術スタック",
		"%s on a laptop and a phone": "ノートパソコンとスマートフォンで表示した %s",

		// Showcases (Cloud page)
		"Built from source": "ソースから描く",
		"View the template": "テンプレートを見る",
		"View the workflow": "ワークフローを見る",
		"Replay the deploy": "デプロイを再生",
		"CREATE_COMPLETE":   "CREATE_COMPLETE",
		"%d resources. Simulated from the template's dependencies and typical creation times.": "リソース %d 個。テンプレートの依存関係と、各リソースの一般的な作成時間からシミュレーションしています。",
		"Dependency graph of %d resources": "リソース %d 個の依存関係グラフ",
		"Stack events":                     "スタックイベント",
		"Select a resource to see its definition and what it waits for.": "リソースを選ぶと、定義と依存先が表示されます。",
		"Waits for":                   "依存先",
		"Latest successful run on %s": "%s の最新の成功した実行",
		"View run":                    "実行を見る",
		"%s pipeline":                 "%s のパイプライン",
		"+%d more":                    "ほか %d 件",

		// Roadmap
		"Goals":    "目標",
		"Learning": "学習",

		// Notes
		"Atom feed (English)": "Atom フィード（英語）",
		"draft":               "下書き",

		// Page descriptions (build.go)
		"AWS and Kubernetes work: certifications, migrations and infrastructure as code.": "AWS と Kubernetes の仕事：資格、移行プロジェクト、Infrastructure as Code。",
		"Open-source tools and platform projects by %s.":                                  "%s のオープンソースツールとプラットフォームプロジェクト。",
		"Where I'm headed: career goals, learning plans and project roadmaps.":            "キャリアの目標、学習計画、プロジェクトのロードマップ。",
		"Short writing on infrastructure, tools and building with AI.":                    "インフラ、ツール、AI を使った開発についての短い文章。",

		// Milestone statuses
		"Done":        "完了",
		"In progress": "進行中",
		"Next":        "次",
		"Later":       "今後",
	},
}

var statusLabels = map[string]string{"done": "Done", "now": "In progress", "next": "Next", "later": "Later"}

// translator returns the string lookup for lang. A missing translation is an
// error, so template execution (and the build) stops and names the string.
func translator(lang string) func(string) (string, error) {
	if lang == "en" {
		return func(s string) (string, error) { return s, nil }
	}
	dict := ui[lang]
	return func(s string) (string, error) {
		if v, ok := dict[s]; ok {
			return v, nil
		}
		return "", fmt.Errorf("no %s translation for UI string %q (add it to ui in i18n.go)", lang, s)
	}
}

// funcsFor builds the template functions for one language.
func funcsFor(lang string) template.FuncMap {
	t := translator(lang)
	prefix := prefixFor(lang)
	date, month := "2 Jan 2006", "Jan 2006"
	if lang == "ja" {
		date, month = "2006年1月2日", "2006年1月"
	}
	return template.FuncMap{
		"t":     t,
		"tf":    func(f string, args ...any) (string, error) { s, err := t(f); return fmt.Sprintf(s, args...), err },
		"url":   func(p string) string { return localPath(p, prefix) },
		"md":    func(s string) template.HTML { return localizeLinks(markdown(s), prefix) },
		"mdi":   func(s string) template.HTML { return localizeLinks(inlineMarkdown(s), prefix) },
		"date":  func(d time.Time) string { return d.Format(date) },
		"month": func(d time.Time) string { return d.Format(month) },
		"iso":   func(d time.Time) string { return d.Format("2006-01-02") },
		"status": func(s string) (string, error) {
			return t(statusLabels[s])
		},
		// langattr marks text that is in a different language from the page,
		// e.g. an untranslated project on a Japanese page.
		"langattr": func(l string) template.HTMLAttr {
			if l == "" || l == lang {
				return ""
			}
			return template.HTMLAttr(`lang="` + l + `"`)
		},
		"year": func() int { return time.Now().Year() },
		// recent hides "Updated" on repos that have been quiet for a while.
		"recent": func(d time.Time) bool { return time.Since(d) < 183*24*time.Hour },
		"add":    func(a, b int) int { return a + b },
		"cond": func(c string, a, b int) int {
			if c != "" {
				return a
			}
			return b
		},
		// dur is a short duration: "45s", "1m 45s".
		"dur": func(s int) string {
			if s < 60 {
				return fmt.Sprintf("%ds", s)
			}
			return fmt.Sprintf("%dm %02ds", s/60, s%60)
		},
		// clock is elapsed time as m:ss, like a stack's event log.
		"clock": func(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) },
		"host": func(u string) string {
			u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
			return strings.TrimSuffix(u, "/")
		},
		"ext":    func(u string) bool { return strings.HasPrefix(u, "http") },
		"active": func(section, path string) bool { return section == path },
	}
}
