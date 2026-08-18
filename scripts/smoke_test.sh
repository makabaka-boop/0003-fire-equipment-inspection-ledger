#!/usr/bin/env bash
# 冒烟测试：构建二进制并以临时 SQLite 启动服务，走完核心闭环后清理。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="$ROOT/bin/fire-ledger-server"
TMPDIR="$(mktemp -d)"
DB="$TMPDIR/fire-ledger.db"
PORT=8080
BASE="http://127.0.0.1:${PORT}"

SERVER_PID=""

cleanup() {
  if [[ -n "$SERVER_PID" ]]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMPDIR"
}
trap cleanup EXIT

echo "==> 构建二进制"
( cd "$ROOT" && go build -o "$BIN" ./cmd/server )

echo "==> 启动服务（临时数据库 $DB）"
DB_PATH="$DB" ADDR=":${PORT}" "$BIN" &
SERVER_PID=$!

echo "==> 等待 8080 端口就绪"
for _ in $(seq 1 50); do
  if curl -sf "$BASE/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

echo "==> 检查 /healthz"
HEALTH="$(curl -s "$BASE/healthz")"
echo "$HEALTH"
echo "$HEALTH" | grep -q '"code":0' || { echo "健康检查失败"; exit 1; }

TODAY="$(date +%F)"

echo "==> 统计基线"
BASE_STATS="$(curl -s "$BASE/stats/overview")"
echo "$BASE_STATS"
BASE_PENDING="$(echo "$BASE_STATS" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["pending_rectify"])')"
BASE_CLOSED="$(echo "$BASE_STATS" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["closed"])')"

echo "==> 创建设施"
FACILITY_JSON="$(curl -s -X POST "$BASE/facilities" -H 'Content-Type: application/json' -d "{\"code\":\"SMOKE-001\",\"type\":\"灭火器\",\"location\":\"冒烟测试点位\",\"status\":\"正常\",\"install_date\":\"2023-01-01\",\"inspect_due_date\":\"2030-12-31\"}")"
echo "$FACILITY_JSON"
echo "$FACILITY_JSON" | grep -q '"code":0' || { echo "创建设施失败"; exit 1; }
FACILITY_ID="$(echo "$FACILITY_JSON" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["id"])')"

echo "==> 异常巡检"
INSPECTION_JSON="$(curl -s -X POST "$BASE/inspections" -H 'Content-Type: application/json' -d "{\"facility_id\":${FACILITY_ID},\"inspector\":\"冒烟测试员\",\"inspect_date\":\"${TODAY}\",\"conclusion\":\"异常\",\"finding\":\"冒烟测试异常\"}")"
echo "$INSPECTION_JSON"
echo "$INSPECTION_JSON" | grep -q '"code":0' || { echo "异常巡检失败"; exit 1; }
INSPECTION_ID="$(echo "$INSPECTION_JSON" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["id"])')"

echo "==> 创建整改单"
RECT_JSON="$(curl -s -X POST "$BASE/rectifications" -H 'Content-Type: application/json' -d "{\"inspection_id\":${INSPECTION_ID},\"issue\":\"冒烟测试问题\",\"deadline\":\"${TODAY}\",\"assignee\":\"冒烟维修员\"}")"
echo "$RECT_JSON"
echo "$RECT_JSON" | grep -q '"code":0' || { echo "创建整改单失败"; exit 1; }
RECT_ID="$(echo "$RECT_JSON" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["id"])')"

echo "==> 断言待整改数量 +1"
MID_STATS="$(curl -s "$BASE/stats/overview")"
MID_PENDING="$(echo "$MID_STATS" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["pending_rectify"])')"
[[ "$MID_PENDING" -eq $((BASE_PENDING + 1)) ]] || { echo "待整改数量断言失败: ${MID_PENDING} != $((BASE_PENDING + 1))"; exit 1; }

echo "==> 整改完成上报"
curl -s -X PUT "$BASE/rectifications/${RECT_ID}/rectify" -H 'Content-Type: application/json' \
  -d "{\"complete_date\":\"${TODAY}\",\"complete_note\":\"冒烟测试已完成\"}" | grep -q '"code":0' || { echo "整改上报失败"; exit 1; }

echo "==> 复检闭环"
curl -s -X PUT "$BASE/rectifications/${RECT_ID}/recheck" -H 'Content-Type: application/json' \
  -d "{\"recheck_date\":\"${TODAY}\",\"recheck_by\":\"冒烟管理员\",\"recheck_conclusion\":\"合格\"}" | grep -q '"code":0' || { echo "复检闭环失败"; exit 1; }

echo "==> 断言已闭环数量 +1"
END_STATS="$(curl -s "$BASE/stats/overview")"
END_CLOSED="$(echo "$END_STATS" | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["closed"])')"
[[ "$END_CLOSED" -eq $((BASE_CLOSED + 1)) ]] || { echo "已闭环数量断言失败: ${END_CLOSED} != $((BASE_CLOSED + 1))"; exit 1; }

echo "==> 审计日志留存断言"
AUDIT="$(curl -s "$BASE/audit-logs?action=recheck&page_size=100")"
echo "$AUDIT" | grep -q 'recheck' || { echo "审计日志未留存"; exit 1; }

echo "==> 冒烟测试通过"
