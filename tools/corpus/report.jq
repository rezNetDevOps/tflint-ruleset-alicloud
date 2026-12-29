def allowed:
  $allowlist | split("\n") | map(
    select(test("^\\s*(#|$)") | not)
    | . as $line
    | (capture("^(?<rule>\\S+)\\s+(?<path>\\S+)\\s+#\\s*(?<reason>\\S.*)$")
       // error("allow-list entry must be \"<rule> <path> # <reason>\": \($line)"))
  );

allowed as $allowed
| ([.issues[] | {
      rule: .rule.name,
      severity: .rule.severity,
      path: .range.filename,
      line: .range.start.line,
      message
    }] +
   [.errors[] | {
      rule: "tflint_error",
      severity: "error",
      path: ((.message | capture("^Failed to run in (?<dir>[^;]+);").dir) // "."),
      line: 0,
      message
    }]) as $findings
| {
    findings: $findings,
    failures: [$findings[] | select(.severity == "error") | . as $f
      | select(any($allowed[]; .rule == $f.rule and .path == $f.path) | not)],
    unused_allowlist: [$allowed[] | . as $a
      | select(any($findings[]; .rule == $a.rule and .path == $a.path) | not)]
  }
