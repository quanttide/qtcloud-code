use std::collections::BTreeMap;
use std::path::Path;

use serde::{Deserialize, Serialize};

const FIELD_TYPES: &[&str] = &[
    "string",
    "text",
    "number",
    "boolean",
    "date",
    "datetime",
    "reference",
];

/// 本地校验问题项。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ValidationIssue {
    pub path: String,
    pub message: String,
}

/// app.yaml 结构声明。
#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Manifest {
    pub name: String,
    #[serde(default)]
    pub title: Option<String>,
    #[serde(default)]
    pub entities: BTreeMap<String, Entity>,
    #[serde(default)]
    pub views: Vec<View>,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Entity {
    #[serde(default)]
    pub title: Option<String>,
    #[serde(default)]
    pub fields: BTreeMap<String, Field>,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Field {
    #[serde(rename = "type")]
    pub kind: String,
    #[serde(default)]
    pub required: bool,
    #[serde(default)]
    pub target: Option<String>,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct View {
    pub id: String,
    #[serde(default)]
    pub title: Option<String>,
    #[serde(rename = "type")]
    pub kind: String,
    pub entity: String,
    #[serde(default)]
    pub columns: Option<Vec<String>>,
    #[serde(default)]
    pub fields: Option<Vec<String>>,
}

/// 解析并校验 app.yaml 文本。
pub fn parse_manifest(raw: &str) -> Result<Manifest, Vec<ValidationIssue>> {
    let manifest: Manifest = serde_yaml::from_str(raw).map_err(|err| {
        vec![ValidationIssue {
            path: "app.yaml".to_string(),
            message: format!("解析失败: {err}"),
        }]
    })?;
    let issues = validate_manifest(&manifest);
    if issues.is_empty() {
        Ok(manifest)
    } else {
        Err(issues)
    }
}

/// 校验已解析的 manifest。
pub fn validate_manifest(manifest: &Manifest) -> Vec<ValidationIssue> {
    let mut issues = Vec::new();
    let mut add = |path: String, message: String| {
        issues.push(ValidationIssue { path, message });
    };

    if manifest.name.trim().is_empty() {
        add("name".to_string(), "必填".to_string());
    } else if !is_app_slug(&manifest.name) {
        add(
            "name".to_string(),
            "须匹配 ^[a-z0-9][a-z0-9-]*$".to_string(),
        );
    }

    for (slug, entity) in &manifest.entities {
        let base = format!("entities.{slug}");
        if !is_entity_slug(slug) {
            add(base.clone(), "实体名须匹配 ^[a-z][a-z0-9-]*$".to_string());
        }
        for (field_name, field) in &entity.fields {
            let path = format!("{base}.fields.{field_name}");
            if !is_field_slug(field_name) {
                add(path.clone(), "字段名须匹配 ^[a-z][a-z0-9_]*$".to_string());
            }
            if field.kind.is_empty() {
                add(format!("{path}.type"), "必填".to_string());
            } else if !FIELD_TYPES.contains(&field.kind.as_str()) {
                add(
                    format!("{path}.type"),
                    format!("不支持的类型 {:?}", field.kind),
                );
            }
            if field.kind == "reference" {
                match &field.target {
                    None => add(
                        format!("{path}.target"),
                        "reference 字段必须指定目标实体".to_string(),
                    ),
                    Some(target) if !manifest.entities.contains_key(target) => add(
                        format!("{path}.target"),
                        format!("目标实体 {target:?} 不存在"),
                    ),
                    Some(_) => {}
                }
            }
        }
    }

    let mut seen_views = std::collections::BTreeSet::new();
    for (index, view) in manifest.views.iter().enumerate() {
        let base = format!("views[{index}]");
        let path = if view.id.is_empty() {
            base.clone()
        } else {
            format!("{base}({})", view.id)
        };
        if view.id.is_empty() {
            add(format!("{base}.id"), "必填".to_string());
        } else if !is_entity_slug(&view.id) {
            add(
                format!("{path}.id"),
                "视图 id 须匹配 ^[a-z][a-z0-9-]*$".to_string(),
            );
        } else if !seen_views.insert(view.id.clone()) {
            add(format!("{path}.id"), format!("视图 id {:?} 重复", view.id));
        }

        let entity = manifest.entities.get(&view.entity);
        if view.entity.is_empty() {
            add(format!("{base}.entity"), "必填".to_string());
        } else if entity.is_none() {
            add(
                format!("{path}.entity"),
                format!("实体 {:?} 不存在", view.entity),
            );
        }

        match view.kind.as_str() {
            "form" => {
                let fields = view.fields.as_deref().unwrap_or(&[]);
                if fields.is_empty() {
                    add(
                        format!("{path}.fields"),
                        "表单视图至少声明一个字段".to_string(),
                    );
                }
                if let Some(entity) = entity {
                    for (idx, field) in fields.iter().enumerate() {
                        if !entity.fields.contains_key(field) {
                            add(
                                format!("{path}.fields[{idx}]"),
                                format!("实体 {:?} 不存在字段 {field:?}", view.entity),
                            );
                        }
                    }
                }
            }
            "table" => {
                let columns = view.columns.as_deref().unwrap_or(&[]);
                if columns.is_empty() {
                    add(
                        format!("{path}.columns"),
                        "表格视图至少声明一列".to_string(),
                    );
                }
                if let Some(entity) = entity {
                    for (idx, field) in columns.iter().enumerate() {
                        if !entity.fields.contains_key(field) {
                            add(
                                format!("{path}.columns[{idx}]"),
                                format!("实体 {:?} 不存在字段 {field:?}", view.entity),
                            );
                        }
                    }
                }
            }
            "" => add(format!("{path}.type"), "必填".to_string()),
            other => add(
                format!("{path}.type"),
                format!("不支持的类型 {other:?}（只支持 form / table）"),
            ),
        }
    }

    issues.sort_by(|a, b| a.path.cmp(&b.path));
    issues
}

/// 校验本地应用目录：manifest、应用名一致性、入口 index.html 与入口相对依赖。
pub fn validate_directory(dir: &Path, expected_app: &str) -> Vec<ValidationIssue> {
    let mut issues = Vec::new();
    let yaml_path = dir.join("app.yaml");
    let raw = match std::fs::read_to_string(&yaml_path) {
        Ok(raw) => raw,
        Err(_) => {
            return vec![ValidationIssue {
                path: "app.yaml".to_string(),
                message: "文件不存在".to_string(),
            }];
        }
    };
    let manifest = match parse_manifest(&raw) {
        Ok(manifest) => manifest,
        Err(parse_issues) => return parse_issues,
    };
    if manifest.name != expected_app {
        issues.push(ValidationIssue {
            path: "name".to_string(),
            message: format!(
                "app.yaml 的 name {:?} 与应用名 {:?} 不一致",
                manifest.name, expected_app
            ),
        });
    }
    let index_path = dir.join("index.html");
    let html = match std::fs::read_to_string(&index_path) {
        Ok(html) => html,
        Err(_) => {
            issues.push(ValidationIssue {
                path: "index.html".to_string(),
                message: "缺少入口 index.html".to_string(),
            });
            issues.sort_by(|a, b| a.path.cmp(&b.path));
            return issues;
        }
    };
    let mut missing = Vec::new();
    let mut escaped = Vec::new();
    for reference in extract_refs(&html) {
        let original = reference.trim().to_string();
        if original.is_empty() || original.starts_with('#') {
            continue;
        }
        let trimmed = original
            .split(['#', '?'])
            .next()
            .unwrap_or("")
            .trim()
            .to_string();
        if trimmed.is_empty() {
            continue;
        }
        let lower = trimmed.to_ascii_lowercase();
        if [
            "//",
            "http://",
            "https://",
            "data:",
            "mailto:",
            "tel:",
            "javascript:",
            "blob:",
        ]
        .iter()
        .any(|prefix| lower.starts_with(prefix))
        {
            continue;
        }
        let without_root = trimmed.trim_start_matches('/');
        if without_root.is_empty() {
            continue;
        }
        let decoded = percent_decode(without_root);
        let mut segments = Vec::new();
        let mut invalid = false;
        for segment in decoded.split('/') {
            match segment {
                "" | "." => continue,
                ".." => {
                    invalid = true;
                    break;
                }
                other => segments.push(other),
            }
        }
        if invalid || segments.is_empty() {
            escaped.push(original);
            continue;
        }
        let relative = segments.join("/");
        if !dir.join(&relative).is_file() {
            missing.push(relative);
        }
    }
    for reference in escaped {
        issues.push(ValidationIssue {
            path: "index.html".to_string(),
            message: format!("引用路径越界: {reference}"),
        });
    }
    missing.sort();
    missing.dedup();
    for relative in missing {
        issues.push(ValidationIssue {
            path: "index.html".to_string(),
            message: format!("引用的资源不存在: {relative}"),
        });
    }
    issues.sort_by(|a, b| a.path.cmp(&b.path));
    issues
}

fn is_app_slug(value: &str) -> bool {
    let mut chars = value.chars();
    match chars.next() {
        Some(c) if c.is_ascii_lowercase() || c.is_ascii_digit() => {}
        _ => return false,
    }
    chars.all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == '-')
}

fn is_entity_slug(value: &str) -> bool {
    let mut chars = value.chars();
    match chars.next() {
        Some(c) if c.is_ascii_lowercase() => {}
        _ => return false,
    }
    chars.all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == '-')
}

fn is_field_slug(value: &str) -> bool {
    let mut chars = value.chars();
    match chars.next() {
        Some(c) if c.is_ascii_lowercase() => {}
        _ => return false,
    }
    chars.all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == '_')
}

fn extract_refs(html: &str) -> Vec<String> {
    let lower = html.to_ascii_lowercase();
    let bytes = html.as_bytes();
    let lower_bytes = lower.as_bytes();
    let mut refs = Vec::new();
    let mut cursor = 0usize;
    while cursor < lower_bytes.len() {
        let next_src = lower[cursor..].find("src=").map(|p| cursor + p);
        let next_href = lower[cursor..].find("href=").map(|p| cursor + p);
        let next_src_sp = lower[cursor..].find("src ").map(|p| cursor + p);
        let next_href_sp = lower[cursor..].find("href ").map(|p| cursor + p);
        let candidates = [next_src, next_href, next_src_sp, next_href_sp];
        let Some(pos) = candidates.into_iter().flatten().min() else {
            break;
        };
        let name_len = if lower[pos..].starts_with("href") {
            4
        } else {
            3
        };
        if pos > 0 {
            let prev = lower_bytes[pos - 1];
            if prev.is_ascii_alphanumeric() || prev == b'-' || prev == b'_' {
                cursor = pos + name_len;
                continue;
            }
        }
        let mut idx = pos + name_len;
        while idx < bytes.len() && bytes[idx].is_ascii_whitespace() {
            idx += 1;
        }
        if idx < bytes.len() && bytes[idx] == b'=' {
            idx += 1;
            while idx < bytes.len() && bytes[idx].is_ascii_whitespace() {
                idx += 1;
            }
            if idx < bytes.len() && (bytes[idx] == b'"' || bytes[idx] == b'\'') {
                let quote = bytes[idx];
                idx += 1;
                let start = idx;
                while idx < bytes.len() && bytes[idx] != quote {
                    idx += 1;
                }
                if idx <= html.len() && start <= idx {
                    refs.push(html[start..idx].to_string());
                }
            }
        }
        cursor = pos + name_len;
    }
    refs
}

fn percent_decode(value: &str) -> String {
    let bytes = value.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut i = 0;
    while i < bytes.len() {
        if bytes[i] == b'%'
            && i + 2 < bytes.len()
            && let (Some(hi), Some(lo)) = (hex_value(bytes[i + 1]), hex_value(bytes[i + 2]))
        {
            out.push(hi * 16 + lo);
            i += 3;
            continue;
        }
        out.push(bytes[i]);
        i += 1;
    }
    String::from_utf8_lossy(&out).to_string()
}

fn hex_value(byte: u8) -> Option<u8> {
    match byte {
        b'0'..=b'9' => Some(byte - b'0'),
        b'a'..=b'f' => Some(byte - b'a' + 10),
        b'A'..=b'F' => Some(byte - b'A' + 10),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const VALID: &str = r#"
name: class-manager
title: 班级管理
entities:
  classes:
    fields:
      name: {type: string, required: true}
      grade: {type: string}
  students:
    fields:
      name: {type: string, required: true}
      class_id: {type: reference, target: classes, required: true}
views:
  - id: classes-table
    type: table
    entity: classes
    columns: [name, grade]
  - id: student-form
    type: form
    entity: students
    fields: [name, class_id]
"#;

    #[test]
    fn test_parse_valid_manifest() {
        let manifest = parse_manifest(VALID).expect("合法 manifest");
        assert_eq!(manifest.name, "class-manager");
        assert_eq!(manifest.entities.len(), 2);
        assert_eq!(manifest.views.len(), 2);
    }

    #[test]
    fn test_parse_invalid_manifest_reports_paths() {
        let raw = "name: Bad Name\nentities:\n  items:\n    fields:\n      owner: {type: reference, target: users}\nviews:\n  - {id: grid, type: kanban, entity: items}\n";
        let issues = parse_manifest(raw).unwrap_err();
        let rendered = issues
            .iter()
            .map(|issue| format!("{}|{}", issue.path, issue.message))
            .collect::<Vec<_>>()
            .join("\n");
        assert!(rendered.contains("name|须匹配"));
        assert!(rendered.contains("entities.items.fields.owner.target|目标实体 \"users\" 不存在"));
        assert!(rendered.contains("views[0](grid).type|不支持的类型"));
    }

    #[test]
    fn test_validate_directory_checks_entry_and_deps() {
        let dir = tempfile::tempdir().unwrap();
        std::fs::write(dir.path().join("app.yaml"), VALID).unwrap();
        std::fs::write(
            dir.path().join("index.html"),
            r#"<link href="style.css"><script src="./app.js"></script><a href="https://example.com/x">x</a>"#,
        )
        .unwrap();
        let issues = validate_directory(dir.path(), "class-manager");
        assert!(issues.iter().any(|i| i.message.contains("style.css")));
        assert!(issues.iter().any(|i| i.message.contains("app.js")));

        std::fs::write(dir.path().join("style.css"), "").unwrap();
        std::fs::write(dir.path().join("app.js"), "").unwrap();
        assert!(validate_directory(dir.path(), "class-manager").is_empty());
        assert!(
            validate_directory(dir.path(), "other-app")
                .iter()
                .any(|i| i.path == "name")
        );
    }

    #[test]
    fn test_extract_refs_and_percent_decode() {
        let refs = extract_refs(r#"<img data-src="skip.png" src="a b.png" href='/x#y'>"#);
        assert_eq!(refs, vec!["a b.png".to_string(), "/x#y".to_string()]);
        assert_eq!(percent_decode("a%20b.png"), "a b.png");
    }
}
