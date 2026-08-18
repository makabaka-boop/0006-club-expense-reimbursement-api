#!/usr/bin/env bash
# smoke_test.sh — 真实启动服务，走通健康检查与全链路，最后清理进程与临时数据。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

BIN="$(mktemp -d)/server"
DB_DSN="${DB_DSN:-root:root@tcp(127.0.0.1:3306)/club_reimbursement?parseTime=true&charset=utf8mb4&loc=Local}"
PORT="${PORT:-8080}"
BASE="http://127.0.0.1:${PORT}"

PID=""
cleanup() {
  if [[ -n "${PID}" ]] && kill -0 "${PID}" 2>/dev/null; then
    kill "${PID}" 2>/dev/null || true
    wait "${PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

echo "==> 编译服务"
go build -o "${BIN}" ./cmd/server

echo "==> 启动服务（端口 ${PORT}）"
DB_DSN="${DB_DSN}" DB_AUTO_MIGRATE=true SERVER_ADDR=":${PORT}" "${BIN}" &
PID=$!

# 等待健康检查就绪
for i in $(seq 1 60); do
  if curl -sf "${BASE}/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.5
done

echo "==> 健康检查"
HC="$(curl -sf "${BASE}/healthz")"
if [[ "$(echo "${HC}" | grep -o '"status":"ok"')" != '"status":"ok"' ]]; then
  echo "FAIL: 健康检查未返回 ok" >&2
  exit 1
fi
echo "OK: ${HC}"

echo "==> 创建草稿报销单"
CREATE="$(curl -sf -X POST "${BASE}/api/v1/reimbursements" \
  -H 'Content-Type: application/json' \
  -d '{
    "club_id":1,
    "applicant_id":1,
    "activity_name":"迎新晚会",
    "activity_date":"2025-01-10",
    "receipt_url":"https://example.com/receipt.png",
    "remark":"测试数据",
    "items":[
      {"category":"活动用品","amount":15000,"description":"横幅","occurred_date":"2025-01-09"}
    ]
  }')"
echo "OK: ${CREATE}"

RID="$(echo "${CREATE}" | grep -o '"reimbursement":{"id":[0-9]*' | grep -o '[0-9]*$')"
if [[ -z "${RID}" ]]; then
  echo "FAIL: 未从创建响应解析出报销单 id" >&2
  exit 1
fi

echo "==> 提交审批"
SUBMIT="$(curl -sf -X POST "${BASE}/api/v1/reimbursements/${RID}/submit" \
  -H 'Content-Type: application/json' -d '{}')"
echo "OK: ${SUBMIT}"

echo "==> 审核通过（指导老师）"
APPROVE="$(curl -sf -X POST "${BASE}/api/v1/reimbursements/${RID}/approve" \
  -H 'Content-Type: application/json' \
  -d '{"reviewer_id":2,"comment":"同意"}')"
echo "OK: ${APPROVE}"

echo "==> 打款登记（财务）"
PAY="$(curl -sf -X POST "${BASE}/api/v1/reimbursements/${RID}/pay" \
  -H 'Content-Type: application/json' \
  -d '{"finance_id":3,"paid_at":"2025-01-11","channel":"银行"}')"
echo "OK: ${PAY}"

echo "==> 归档"
ARCHIVE="$(curl -sf -X POST "${BASE}/api/v1/reimbursements/${RID}/archive" \
  -H 'Content-Type: application/json' \
  -d '{"operator_id":3}')"
echo "OK: ${ARCHIVE}"

echo "==> 校验状态为 archived"
if [[ "$(echo "${ARCHIVE}" | grep -o '"status":"archived"')" != '"status":"archived"' ]]; then
  echo "FAIL: 归档后状态不是 archived" >&2
  exit 1
fi

echo "==> 查询变更历史"
HIST="$(curl -sf "${BASE}/api/v1/reimbursements/${RID}/history?page=1&page_size=20")"
echo "OK: ${HIST}"

echo "==> 重复提交应返回 409（已归档不可再提交）"
RESP="$(curl -s -o /dev/null -w '%{http_code}' -X POST "${BASE}/api/v1/reimbursements/${RID}/submit" \
  -H 'Content-Type: application/json' -d '{}')"
if [[ "${RESP}" != "409" ]]; then
  echo "FAIL: 重复提交通过非 409，得到 ${RESP}" >&2
  exit 1
fi
echo "OK: 冲突响应 ${RESP}"

echo "==> 全链路冒烟通过"
