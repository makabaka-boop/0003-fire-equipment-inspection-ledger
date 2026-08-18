const API = "";

async function api(path, opts = {}) {
  const res = await fetch(API + path, {
    headers: { "Content-Type": "application/json", "X-Operator": "前端操作员" },
    ...opts,
  });
  const body = await res.json().catch(() => ({ code: 50000, message: "响应解析失败" }));
  if (body.code !== 0) {
    toast(`[${body.code}] ${body.message}`, true);
    return null;
  }
  return body.data;
}

function toast(msg, isErr = false) {
  const t = document.getElementById("toast");
  t.textContent = msg;
  t.className = "toast show" + (isErr ? " error" : "");
  clearTimeout(t._timer);
  t._timer = setTimeout(() => (t.className = "toast"), 3000);
}

function el(tag, cls, text) {
  const n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text !== undefined) n.textContent = text;
  return n;
}

const app = document.getElementById("app");
let currentPage = "stats";

const pages = { stats, facilities, inspections, rectifications, audit };

function render() {
  pages[currentPage]();
}

document.querySelectorAll("nav button").forEach((b) => {
  b.addEventListener("click", () => {
    document.querySelectorAll("nav button").forEach((x) => x.classList.remove("active"));
    b.classList.add("active");
    currentPage = b.dataset.page;
    render();
  });
});

async function stats() {
  const data = await api("/stats/overview");
  if (!data) return;
  const grid = el("div", "stats-grid");
  const cards = [
    ["pending_inspect", "待检", () => goFacilities()],
    ["due_soon", "临期", () => goFacilities()],
    ["pending_rectify", "待整改", () => goRect()],
    ["closed", "已闭环", () => goRect()],
  ];
  for (const [key, label, fn] of cards) {
    const c = el("div", "stat-card");
    c.append(el("div", "num", String(data[key] ?? 0)), el("div", "label", label));
    c.onclick = fn;
    grid.appendChild(c);
  }
  const byType = el("div", "card");
  byType.append(el("h2", "", "按设施类型分布"));
  const tbl = el("table");
  const hr = document.createElement("tr");
  hr.append(el("th", "", "类型"), el("th", "", "数量"));
  tbl.appendChild(hr);
  for (const r of data.by_type || []) {
    const tr = document.createElement("tr");
    tr.append(el("td", "", r.type), el("td", "", String(r.count)));
    tbl.appendChild(tr);
  }
  byType.appendChild(tbl);
  app.replaceChildren(grid, byType);
}

function goFacilities() { switchPage("facilities"); }
function goRect() { switchPage("rectifications"); }
function switchPage(p) {
  currentPage = p;
  document.querySelectorAll("nav button").forEach((x) => x.classList.toggle("active", x.dataset.page === p));
  render();
}

async function facilities() {
  const data = await api("/facilities?page=1&page_size=50");
  const card = el("div", "card");
  card.append(el("h2", "", "设施台账"));
  const bar = el("div", "toolbar");
  const typeS = el("select");
  ["", "灭火器", "消火栓", "喷淋", "烟感", "应急灯", "其他"].forEach((t) => {
    const o = document.createElement("option"); o.value = t; o.textContent = t || "全部类型"; typeS.appendChild(o);
  });
  const locI = el("input"); locI.placeholder = "位置";
  const newBtn = el("button", "", "新建设施");
  newBtn.onclick = () => facilityForm(null);
  bar.append(typeS, locI, newBtn);
  const tbl = el("table");
  const hr = document.createElement("tr");
  ["编号", "类型", "位置", "状态", "检定到期", "操作"].forEach((h) => hr.append(el("th", "", h)));
  tbl.appendChild(hr);
  const items = (data && data.items) || [];
  for (const f of items) {
    const tr = document.createElement("tr");
    tr.append(
      el("td", "", f.code), el("td", "", f.type), el("td", "", f.location),
      el("td", "", f.status), el("td", "", f.inspect_due_date)
    );
    const ops = el("td");
    const editBtn = el("button", "", "编辑"); editBtn.onclick = () => facilityForm(f);
    const delBtn = el("button", "", "删除"); delBtn.onclick = async () => { await api(`/facilities/${f.id}`, { method: "DELETE" }); facilities(); };
    ops.append(editBtn, delBtn);
    tr.appendChild(ops);
    tbl.appendChild(tr);
  }
  card.append(bar, tbl);
  app.replaceChildren(card);
}

async function facilityForm(f) {
  const card = el("div", "card");
  const isEdit = !!f;
  card.append(el("h2", "", isEdit ? "编辑设施" : "新建设施"));
  const fields = [
    ["code", "编号"], ["type", "类型"], ["location", "位置"], ["status", "状态"],
    ["install_date", "安装日期"], ["inspect_due_date", "检定到期日"],
  ];
  const inputs = {};
  for (const [key, label] of fields) {
    const row = el("div", "toolbar");
    row.append(el("span", "", label + ": "));
    const inp = el("input"); inp.placeholder = label; inp.value = (f && f[key]) || "";
    inputs[key] = inp; row.appendChild(inp);
    card.appendChild(row);
  }
  const save = el("button", "", "保存");
  save.onclick = async () => {
    const body = {};
    for (const k of Object.keys(inputs)) body[k] = inputs[k].value;
    const method = isEdit ? "PUT" : "POST";
    const path = isEdit ? `/facilities/${f.id}` : "/facilities";
    const r = await api(path, { method, body: JSON.stringify(body) });
    if (r) render();
  };
  const back = el("button", "secondary", "返回"); back.onclick = render;
  card.append(save, back);
  app.replaceChildren(card);
}

async function inspections() {
  const data = await api("/inspections?page=1&page_size=50");
  const card = el("div", "card");
  card.append(el("h2", "", "巡检记录"));
  const bar = el("div", "toolbar");
  const facI = el("input"); facI.placeholder = "设施 ID";
  const dateI = el("input"); dateI.placeholder = "巡检日期 YYYY-MM-DD"; dateI.value = new Date().toISOString().slice(0, 10);
  const conclS = el("select");
  ["正常", "异常"].forEach((c) => { const o = document.createElement("option"); o.value = c; o.textContent = c; conclS.appendChild(o); });
  const findI = el("input"); findI.placeholder = "发现";
  const newBtn = el("button", "", "新建巡检");
  newBtn.onclick = async () => {
    const body = { facility_id: parseInt(facI.value), inspector: "前端操作员", inspect_date: dateI.value, conclusion: conclS.value, finding: findI.value };
    const r = await api("/inspections", { method: "POST", body: JSON.stringify(body) });
    if (r) {
      if (conclS.value === "异常") await createRect(r.id);
      inspections();
    }
  };
  bar.append(facI, dateI, conclS, findI, newBtn);
  const tbl = el("table");
  const hr = document.createElement("tr");
  ["ID", "设施", "巡检人", "日期", "结论", "发现", "操作"].forEach((h) => hr.append(el("th", "", h)));
  tbl.appendChild(hr);
  for (const it of (data && data.items) || []) {
    const tr = document.createElement("tr");
    if (it.conclusion === "异常") tr.className = "abnormal";
    tr.append(
      el("td", "", String(it.id)), el("td", "", String(it.facility_id)), el("td", "", it.inspector),
      el("td", "", it.inspect_date), el("td", "", it.conclusion), el("td", "", it.finding)
    );
    const ops = el("td");
    if (it.conclusion === "异常") {
      const b = el("button", "", "创建整改单"); b.onclick = () => createRect(it.id); ops.appendChild(b);
    }
    tr.appendChild(ops);
    tbl.appendChild(tr);
  }
  card.append(bar, tbl);
  app.replaceChildren(card);
}

async function createRect(inspectionId) {
  await api("/rectifications", { method: "POST", body: JSON.stringify({ inspection_id: inspectionId, issue: "异常处置", deadline: new Date().toISOString().slice(0, 10), assignee: "工程维修" }) });
}

async function rectifications() {
  const data = await api("/rectifications?page=1&page_size=100");
  const card = el("div", "card");
  card.append(el("h2", "", "整改单看板"));
  const board = el("div", "board");
  const cols = { "待整改": [], "整改中": [], "待复检": [], "已闭环": [] };
  for (const r of (data && data.items) || []) (cols[r.status] = cols[r.status] || []).push(r);
  for (const [status, list] of Object.entries(cols)) {
    const col = el("div", "board-col");
    col.append(el("h3", "", status));
    for (const r of list) {
      const item = el("div", "board-item");
      if (status === "已闭环") item.className += " rect-closed";
      else if (status === "待整改" || status === "整改中") item.className += " rect-pending";
      item.append(el("div", "", `#${r.id} 设施${r.facility_id}: ${r.issue}`), el("div", "", `责任人: ${r.assignee}`));
      if (status === "待整改" || status === "整改中") {
        const b = el("button", "", "完成整改"); b.onclick = async () => { await api(`/rectifications/${r.id}/rectify`, { method: "PUT", body: JSON.stringify({ complete_date: new Date().toISOString().slice(0, 10), complete_note: "已完成" }) }); rectifications(); };
        item.appendChild(b);
      } else if (status === "待复检") {
        const pass = el("button", "", "复检合格"); pass.onclick = () => doRecheck(r.id, "合格");
        const fail = el("button", "", "复检不合格"); fail.onclick = () => doRecheck(r.id, "不合格");
        item.append(pass, fail);
      }
      col.appendChild(item);
    }
    board.appendChild(col);
  }
  card.append(board);
  app.replaceChildren(card);
}

async function doRecheck(id, conclusion) {
  await api(`/rectifications/${id}/recheck`, { method: "PUT", body: JSON.stringify({ recheck_date: new Date().toISOString().slice(0, 10), recheck_by: "消防管理员", recheck_conclusion: conclusion }) });
  rectifications();
}

async function audit() {
  const data = await api("/audit-logs?page=1&page_size=100");
  const card = el("div", "card");
  card.append(el("h2", "", "审计日志"));
  const tbl = el("table");
  const hr = document.createElement("tr");
  ["ID", "资源", "动作", "操作人", "原因", "快照"].forEach((h) => hr.append(el("th", "", h)));
  tbl.appendChild(hr);
  for (const a of (data && data.items) || []) {
    const tr = document.createElement("tr");
    tr.append(
      el("td", "", String(a.id)), el("td", "", `${a.resource_type}#${a.resource_id}`),
      el("td", "", a.action), el("td", "", a.operator), el("td", "", a.reason)
    );
    const snap = el("td"); const pre = el("pre", "snapshot", a.snapshot); snap.appendChild(pre);
    tr.appendChild(snap);
    tbl.appendChild(tr);
  }
  card.append(tbl);
  app.replaceChildren(card);
}

render();
