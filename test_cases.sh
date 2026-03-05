#!/bin/bash
# Test cases for gh-luaexpr

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m' # No Color

PASSED=0
FAILED=0

test_case() {
  local name="$1"
  local input="$2"
  local expected="$3"

  echo "Testing: $name"
  result=$(./gh-luaexpr "$input" 2>&1)

  if [ "$result" = "$expected" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((PASSED++))
  else
    echo -e "${RED}✗ FAIL${NC}"
    echo "  Input:    $input"
    echo "  Expected: $expected"
    echo "  Got:      $result"
    ((FAILED++))
  fi
  echo
}

echo "=== Running gh-luaexpr Test Suite ==="
echo

# Basic Cases
test_case "Simple if/then/else" \
  "needs.job.result == \"success\" then \"deploy\" else \"skip\" end" \
  "(needs.job.result == \"success\") && \"deploy\" || \"skip\""

test_case "If/then/elseif/else" \
  "if github.ref == \"refs/heads/main\" then \"prod\" elseif github.ref == \"refs/heads/staging\" then \"staging\" else \"dev\" end" \
  "(github.ref == \"refs/heads/main\") && \"prod\" || (github.ref == \"refs/heads/staging\") && \"staging\" || \"dev\""

test_case "Multiple elseif branches" \
  "if a == \"1\" then \"one\" elseif a == \"2\" then \"two\" elseif a == \"3\" then \"three\" else \"other\" end" \
  "(a == \"1\") && \"one\" || (a == \"2\") && \"two\" || (a == \"3\") && \"three\" || \"other\""

test_case "Without 'if' keyword prefix" \
  "needs.job.result == \"success\" then \"yes\" else \"no\" end" \
  "(needs.job.result == \"success\") && \"yes\" || \"no\""

# Logical Operators
test_case "Condition with 'and'" \
  "if needs.job1.result == \"success\" and needs.job2.result == \"success\" then \"proceed\" else \"skip\" end" \
  "(needs.job1.result == \"success\" && needs.job2.result == \"success\") && \"proceed\" || \"skip\""

test_case "Condition with 'or'" \
  "if needs.job.result == \"success\" or needs.job.result == \"skipped\" then \"ok\" else \"fail\" end" \
  "(needs.job.result == \"success\" || needs.job.result == \"skipped\") && \"ok\" || \"fail\""

test_case "Condition with 'not'" \
  "if not needs.job.result == \"failure\" then \"continue\" else \"stop\" end" \
  "(!needs.job.result == \"failure\") && \"continue\" || \"stop\""

test_case "Complex: (A and B) or (C and D)" \
  "if (a == \"1\" and b == \"2\") or (c == \"3\" and d == \"4\") then \"yes\" else \"no\" end" \
  "((a == \"1\" && b == \"2\") || (c == \"3\" && d == \"4\")) && \"yes\" || \"no\""

# Nested Expressions
test_case "Nested if in then value" \
  "if github.ref == \"refs/heads/main\" then if needs.test.result == \"success\" then \"prod\" else \"staging\" end else \"dev\" end" \
  "(github.ref == \"refs/heads/main\") && ((needs.test.result == \"success\") && \"prod\" || \"staging\") || \"dev\""

test_case "Nested if in else value" \
  "if a == \"1\" then \"one\" else if b == \"2\" then \"two\" else \"other\" end end" \
  "(a == \"1\") && \"one\" || ((b == \"2\") && \"two\" || \"other\")"

# Edge Cases
test_case "Single quotes in strings" \
  "if name == 'John' then 'Hello' else 'Goodbye' end" \
  "(name == 'John') && 'Hello' || 'Goodbye'"

test_case "GitHub context variables" \
  "if needs.build.outputs.version == \"1.0.0\" then github.event.pull_request.head.ref else \"unknown\" end" \
  "(needs.build.outputs.version == \"1.0.0\") && github.event.pull_request.head.ref || \"unknown\""

test_case "Comparison operators" \
  "if count > 5 then \"many\" elseif count >= 1 then \"some\" else \"none\" end" \
  "(count > 5) && \"many\" || (count >= 1) && \"some\" || \"none\""

test_case "Empty string values" \
  "if value == \"\" then \"empty\" else \"not-empty\" end" \
  "(value == \"\") && \"empty\" || \"not-empty\""

test_case "Job names with hyphens" \
  "if needs.build-and-test.result == \"success\" then \"deploy\" else \"skip\" end" \
  "(needs.build-and-test.result == \"success\") && \"deploy\" || \"skip\""

test_case "Mixed operators with precedence" \
  "if not a and b or c then \"yes\" else \"no\" end" \
  "((!a && b) || c) && \"yes\" || \"no\""

test_case "Less than or equal" \
  "if x <= 10 then \"small\" else \"large\" end" \
  "(x <= 10) && \"small\" || \"large\""

test_case "Not equal operator" \
  "if status != \"failed\" then \"ok\" else \"error\" end" \
  "(status != \"failed\") && \"ok\" || \"error\""

# Without outer if/end keywords
test_case "No if/end - simple condition" \
  "status == \"success\" then \"ok\" else \"fail\"" \
  "(status == \"success\") && \"ok\" || \"fail\""

test_case "No if/end - with elseif" \
  "x == 1 then \"one\" elseif x == 2 then \"two\" else \"other\"" \
  "(x == 1) && \"one\" || (x == 2) && \"two\" || \"other\""

test_case "No if/end - with logical operators" \
  "a == \"1\" and b == \"2\" then \"yes\" else \"no\"" \
  "(a == \"1\" && b == \"2\") && \"yes\" || \"no\""

test_case "No if/end - complex condition" \
  "(x > 5 and y < 10) or z == 0 then \"valid\" else \"invalid\"" \
  "((x > 5 && y < 10) || z == 0) && \"valid\" || \"invalid\""

# Extra whitespace variations
test_case "Extra spaces around operators" \
  "if   a   ==   \"1\"   then   \"one\"   else   \"other\"   end" \
  "(a == \"1\") && \"one\" || \"other\""

test_case "Extra spaces in condition" \
  "if  needs.job.result  ==  \"success\"  and  needs.job.outputs.deploy  ==  \"true\"  then  \"deploy\"  else  \"skip\"  end" \
  "(needs.job.result == \"success\" && needs.job.outputs.deploy == \"true\") && \"deploy\" || \"skip\""

test_case "Minimal spaces" \
  "if a==\"1\"then\"one\"else\"other\"end" \
  "(a == \"1\") && \"one\" || \"other\""

test_case "Leading and trailing spaces" \
  "  if status == \"ok\" then \"proceed\" else \"stop\" end  " \
  "(status == \"ok\") && \"proceed\" || \"stop\""

# Multi-line expressions
test_case "Multi-line with newlines" \
  "if github.ref == \"refs/heads/main\"
then \"production\"
elseif github.ref == \"refs/heads/staging\"
then \"staging\"
else \"development\"
end" \
  "(github.ref == \"refs/heads/main\") && \"production\" || (github.ref == \"refs/heads/staging\") && \"staging\" || \"development\""

test_case "Multi-line complex condition" \
  "if needs.build.result == \"success\"
and needs.test.result == \"success\"
and needs.lint.result == \"success\"
then \"deploy\"
else \"skip\"
end" \
  "(needs.build.result == \"success\" && needs.test.result == \"success\" && needs.lint.result == \"success\") && \"deploy\" || \"skip\""

test_case "Multi-line nested expression" \
  "if github.ref == \"refs/heads/main\"
then if needs.test.result == \"success\"
     then \"prod\"
     else \"staging\"
     end
else \"dev\"
end" \
  "(github.ref == \"refs/heads/main\") && ((needs.test.result == \"success\") && \"prod\" || \"staging\") || \"dev\""

test_case "Multi-line without if/end" \
  "status == \"success\"
then \"ok\"
else \"fail\"" \
  "(status == \"success\") && \"ok\" || \"fail\""

# Actual pain that caused this to be built
test_case "Nested expressions with function calls" \
  "if needs.setup.outputs.is-ent-branch == 'true' and (needs.setup.outputs.workflow-trigger == 'schedule' or needs.setup.outputs.workflow-trigger == 'pull_request' and contains(fromJSON(needs.setup.outputs.changed-files).groups, 'hcp') or contains(fromJSON(needs.setup.outputs.labels), 'hcp/build-image') or contains(fromJSON(needs.setup.outputs.labels), 'hcp/test')) then 'true' else 'false' end" \
    "needs.setup.outputs.is-ent-branch == 'true' && (needs.setup.outputs.workflow-trigger == 'schedule' || (needs.setup.outputs.workflow-trigger == 'pull_request' && contains(fromJSON(needs.setup.outputs.changed-files).groups, 'hcp')) || contains(fromJSON(needs.setup.outputs.labels), 'hcp/build-image') || contains(fromJSON(needs.setup.outputs.labels), 'hcp/test'))"

# Summary
echo "==================================="
echo "Test Results:"
echo -e "${GREEN}Passed: $PASSED${NC}"
if [ $FAILED -gt 0 ]; then
  echo -e "${RED}Failed: $FAILED${NC}"
  exit 1
else
  echo "Failed: 0"
  echo -e "${GREEN}All tests passed!${NC}"
fi
