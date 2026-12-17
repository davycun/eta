import { currentUser, client, signOut, redirectLogin } from "./session.js";
import { now, offset, clock, validate, overlaps } from "./model.js";

const $ = (s) => document.querySelector(s);
const esc = (value) =>
  String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
const paths = {
  plus: "M12 5v14M5 12h14",
  left: "m15 6-6 6 6 6",
  right: "m9 6 6 6-6 6",
  close: "M6 6l12 12M18 6 6 18",
  search: "M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0Zm-2 5 6 6",
  calendar:
    "M5 5h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V7q0-2 2-2M7 3v4M17 3v4M3 10h18",
  user: "M15 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM3 21q0-7 8-7t8 7M17 5q5 3 0 6m2 4q3 1 3 5",
  refresh: "M20 11a8 8 0 1 0-2 7M20 4v7h-7",
  board: "M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
  door: "M3 21h18M6 21V3h12v18M14 12v1",
  login: "M14 4h6v16h-6M3 12h12m-5-5 5 5-5 5",
};
const icon = (key, n = 17) =>
  `<svg width="${n}" height="${n}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[key]}"/></svg>`;
function illustration(i) {
  const color = [
    "#c58c54",
    "#7796ad",
    "#8d9d85",
    "#b27d68",
    "#8987a1",
    "#719f9a",
  ][i % 6];
  const chair = (x, y) =>
    `<g transform="translate(${x} ${y})"><path stroke="#373e44" stroke-width="2.5" d="M0 7v15m-8 3 8-4 9 4"/><rect x="-11" y="-7" width="22" height="21" rx="5" fill="#343b45"/><rect x="-10" y="-6" width="19" height="14" rx="4" fill="${color}"/></g>`;
  return `<svg class="thumb" viewBox="0 0 160 110" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
  <rect width="160" height="110" fill="#e6e3df"/><path fill="${color}" d="M0 0h160l-37 22H38Z" opacity=".5"/><path fill="#fff" d="M43 6h73l-7 6H49Z"/>
  <path fill="${color}" opacity=".58" d="M38 22h85v50H38Z"/><path fill="#c5b9a8" d="M0 94l38-22h85l37 22v16H0Z"/>
  <path fill="#e8f5ff" d="M0 1l38 21v50L0 94Z"/><path stroke="#7c898c" stroke-width="3" d="M9 6v83M26 16v63M38 21v52M0 57l38-4"/>
  <path fill="${color}" d="M123 22l37-22v94l-37-22Z"/><path stroke="#fff" opacity=".45" stroke-width="2" d="M131 18v58M140 12v70M150 6v82"/>
  <rect x="57" y="29" width="46" height="27" rx="2" fill="#252b36"/><path fill="#536375" d="M60 32h40v21Z"/>
  ${chair(53, 63)}${chair(107, 63)}${chair(28, 82)}${chair(130, 82)}
  <path fill="#694f3c" d="M19 94h120v5H19Z"/><path fill="#fcf0dd" d="M57 61h45l37 33H19Z"/><path fill="#b0a69a" d="M70 70h20l3 5H67Z"/>
  ${chair(53, 96)}${chair(107, 96)}</svg>`;
}
const span = (b) => clock(b.start) + " – " + clock(b.end);
const dateLabel = (d) =>
  Number(d.slice(5, 7)) + "月" + Number(d.slice(8)) + "日";
const label = (r) =>
  r.room_name + " · " + r.floor_label + " · " + r.capacity + " 人";
let day = now().day,
  tab = "board",
  state = { rooms: [], bookings: [], mine: [] },
  loading = false,
  seq = 0;
let timer;
function toast(msg) {
  clearTimeout(timer);
  $("#toast").textContent = msg;
  timer = setTimeout(() => ($("#toast").textContent = ""), 3600);
}
const user = currentUser();
const service = user && client.eta(user);
async function api(route, body = {}) {
  if (!currentUser()) {
    redirectLogin(true);
    throw Object.assign(Error("会话已失效"), { status: 401 });
  }
  try {
    switch (route) {
      case "view":
        return await service.view(body.day);
      case "rooms":
        return await service.addRoom(body);
      case "book":
        return await service.book(body);
      case "cancel":
        return await service.cancel(body.key);
      case "logout":
        return await signOut(service);
      default:
        throw Error("未知操作");
    }
  } catch (error) {
    if (error.status === 401) redirectLogin(true);
    throw error;
  }
}
async function load(silent = false) {
  const n = ++seq;
  loading = true;
  if (!silent) $("#refresh").disabled = true;
  try {
    const data = await api("view", { day });
    if (n !== seq) return;
    state = data;
    document.body.hidden = false;
    render();
  } catch (err) {
    if (n !== seq) return;
    if (err.status === 401) return;
    document.body.hidden = false;
    toast(err.message);
    if (!silent) render();
  } finally {
    if (n === seq) {
      loading = false;
      $("#refresh").disabled = false;
    }
  }
}
const dialog = $("#modal");
dialog.onclose = () => {
  if (!dialog.open) dialog.replaceChildren();
};
function openForm(title, html, submitLabel, run, danger = false) {
  dialog.innerHTML = `<form><div class="line"><h2>${title}</h2><button type="button" aria-label="关闭" data-close>${icon("close", 20)}</button></div>${html}
  <div role="alert" class="error"></div><div class="actions"><button class="secondary" type="button" data-close>${run ? "返回" : "关闭"}</button>
  ${run ? `<button type="submit" class="${danger ? "danger" : "primary"}">${submitLabel}</button>` : ""}</div></form>`;
  dialog
    .querySelectorAll("[data-close]")
    .forEach((btn) => (btn.onclick = () => dialog.close()));
  const form = dialog.querySelector("form");
  form.onsubmit = async (e) => {
    e.preventDefault();
    const submit = form.querySelector("[type=submit]");
    if (!run || submit.disabled) return;
    submit.disabled = true;
    dialog.oncancel = (e) => e.preventDefault();
    form.querySelectorAll("[data-close]").forEach((b) => (b.disabled = true));
    try {
      const message = await run(Object.fromEntries(new FormData(form)));
      dialog.close();
      if (message === null) return;
      await load();
      toast(message);
    } catch (err) {
      form.querySelector(".error").textContent = err.message;
      submit.disabled = false;
    } finally {
      dialog.oncancel = null;
      form
        .querySelectorAll("[data-close]")
        .forEach((b) => (b.disabled = false));
    }
  };
  dialog.showModal();
  return form.elements;
}
function account() {
  openForm(
    "退出登录",
    "退出后需要重新登录才能查看和预约会议室。",
    "退出",
    async () => {
      await api("logout");

      return null;
    },
  );
}
function addRoom() {
  openForm(
    "添加会议室",
    `<p class="note">将添加到共享会议室目录</p>
  <label>会议室名称<input name="room_name" maxlength="40" required placeholder="例如 云杉 · 301"></label>
  <div class="cluster"><label>楼层<input name="floor_label" maxlength="20" placeholder="3F" required></label>
  <label>容量<input name="capacity" required type="number" min="1" max="500" value="8"></label></div>
  <label>设备<input name="equipment" maxlength="60" placeholder="例如 电视、白板" required></label>`,
    "添加",
    async (b) => {
      await api("rooms", {
        ...b,
        room_name: b.room_name.trim(),
        capacity: +b.capacity,
      });
      clearFilters();
      return "已添加会议室";
    },
  );
}
function clearFilters() {
  $("#capacity").value = "0";
  $("#search").value = "";
}
function availableRooms() {
  return state.rooms.filter(
    (r) =>
      r.capacity >= Number($("#capacity").value) &&
      label(r).toLowerCase().includes($("#search").value.trim().toLowerCase()),
  );
}
function book(id, start) {
  if (loading) return toast("日程加载中");
  if (!state.rooms.length) return addRoom();
  const today = now();
  let date = day < today.day ? today.day : day;
  if (date === today.day && today.minute > 1170) date = offset(date, 1);
  let busy = state.bookings;
  const options = state.rooms
    .map((r) => `<option value="${esc(r.id)}">${esc(label(r))}</option>`)
    .join("");
  const f = openForm(
    "预约会议室",
    `<p class="note">${esc(state.name)} · 北京时间</p>
    <label>会议主题<input name="subject" required maxlength="60" placeholder="填写会议主题"></label>
    <label>会议室<select name="room_id">${options}</select></label>
    <div class="cluster"><label>预约日期<input name="day" type="date" min="${today.day}" max="${offset(today.day, 90)}" value="${date}" required></label>
    <label>参会人数<input type="number" name="attendees" value="1" min="1" required></label></div>
    <div class="cluster"><label>开始时间<select name="start" required></select></label><label>结束时间<select name="end" required></select></label></div>`,
    "确认预约",
    async (b) => {
      const value = {
        ...b,
        subject: b.subject.trim(),
        attendees: +b.attendees,
        start: +b.start,
        end: +b.end,
      };
      validate(
        value,
        state.rooms.find((r) => r.id === value.room_id),
      );
      await api("book", value);
      day = value.day;
      tab = "board";
      clearFilters();
      return "预约成功";
    },
  );
  f.room_id.value = id || availableRooms()[0]?.id || state.rooms[0].id;
  const opt = (n) => `<option value="${n}">${clock(n)}</option>`;
  function ends() {
    const t = +f.start.value;
    f.end.innerHTML = "";
    for (let i = t + 30; t && i <= 1200; i += 30) {
      if (occupied(i - 30)) break;
      f.end.insertAdjacentHTML("beforeend", opt(i));
    }
    if (f.end.options.length > 1) f.end.selectedIndex = 1;
  }
  function occupied(t) {
    return busy.some((b) =>
      overlaps(b, {
        room_id: f.room_id.value,
        day: f.day.value,
        start: t,
        end: t + 30,
      }),
    );
  }
  function starts() {
    const r = state.rooms.find((r) => r.id === f.room_id.value);
    f.attendees.max = r.capacity;
    const old = start ?? +f.start.value;
    start = null;
    f.start.innerHTML = "";
    for (let i = 480; i < 1200; i += 30) {
      if ((f.day.value === today.day && i < today.minute) || occupied(i))
        continue;
      f.start.insertAdjacentHTML("beforeend", opt(i));
    }
    if ([...f.start.options].some((o) => +o.value === old)) f.start.value = old;
    if (!f.start.options.length)
      f.start.innerHTML = '<option value="">无可用时段</option>';
    ends();
  }
  f.room_id.onchange = starts;
  f.day.onchange = async () => {
    const date = f.day.value;
    if (!date) return;
    f.start.innerHTML = f.end.innerHTML = "";
    try {
      const items = (await api("view", { day: date })).bookings;
      if (date !== f.day.value) return;
      busy = items;
      starts();
    } catch (err) {
      toast(err.message);
    }
  };
  f.start.onchange = ends;
  starts();
}
function details(b) {
  const r = state.rooms.find((r) => r.id === b.room_id);
  const can =
    b.mine &&
    (b.day > now().day || (b.day === now().day && b.end > now().minute));
  openForm(
    "预约详情",
    `<div class="note">${esc(b.day)}　${span(b)}</div><h3 class="detail">${esc(b.subject)}</h3>
  <p>${esc(r ? label(r) : "会议室已移除")}</p><p class="meta">预约人　${esc(b.host)}　·　${Number(b.attendees)} 人参会</p>`,
    "取消预约",
    can
      ? async () => {
          if (!confirm("确认取消这次预约？")) throw Error("已保留原预约");
          await api("cancel", { key: b.booking_key });
          return "预约已取消";
        }
      : null,
    true,
  );
}
function render() {
  const titles = { board: "会议室日程", mine: "我的预约", rooms: "会议室目录" };
  document
    .querySelectorAll("nav button")
    .forEach((el) => el.classList.toggle("active", el.dataset.tab === tab));
  $("#account").innerHTML =
    `<span class="avatar">${esc(state.name?.[0])}</span><span class="who">${esc(state.name)}</span><button>退出</button>`;
  $("#account button").onclick = account;
  $("#heading").textContent = titles[tab];
  $("#sub").textContent =
    tab === "mine"
      ? "今天及之后由我发起的会议"
      : tab === "rooms"
        ? "查看空间容量和可用设备"
        : `${dateLabel(day)} · ${state.rooms.length} 间会议室，${state.bookings.length} 场会议`;
  $("#action").innerHTML =
    icon("plus", 19) +
    (tab === "rooms" || !state.rooms.length ? "添加会议室" : "新建预约");
  $("#action").onclick = () =>
    tab === "rooms" || !state.rooms.length ? addRoom() : book();
  $("#board").hidden = tab !== "board";
  $("#other").hidden = tab === "board";
  if (tab === "board") {
    dates();
    schedule();
  } else cards();
}
function go(value) {
  if (!value || value > offset(now().day, 90))
    return toast("最多提前 90 天预约");
  day = value;
  load();
}
function dates() {
  const monday = offset(day, -((new Date(day).getUTCDay() + 6) % 7));
  $("#datebar").innerHTML =
    `<button class="month">${icon("calendar", 20)}${day.slice(0, 4)}年${+day.slice(5, 7)}月<input type="date" aria-label="选择日期" value="${day}" max="${offset(now().day, 90)}"></button>
    <button id="today">今天</button><button id="prev" aria-label="上一周">${icon("left")}</button><button id="next" aria-label="下一周">${icon("right")}</button>`;
  $("#datebar input").onchange = (e) => go(e.target.value);
  $("#today").onclick = () => go(now().day);
  $("#prev").onclick = () => go(offset(day, -7));
  $("#next").onclick = () => go(offset(day, 7));
  $("#week").innerHTML = Array.from("一二三四五六日", (s, i) => {
    const d = offset(monday, i);
    return `<button data-day="${d}" class="${d === day ? "selected" : ""} ${d === now().day ? "today" : ""}" aria-pressed="${d === day}">${d === now().day ? "今天" : "周" + s}<strong>${d.slice(8)}</strong></button>`;
  }).join("");
  $("#week")
    .querySelectorAll("button")
    .forEach((b) => (b.onclick = () => go(b.dataset.day)));
}
function roomInfo(r) {
  openForm(
    "会议室信息",
    `<h3>${esc(label(r))}</h3><p class="detail">${esc(r.equipment)}</p>`,
    "选择时段",
    null,
  );
  const btn = document.createElement("button");
  btn.className = "primary";
  btn.textContent = "立即预约";
  btn.onclick = () => {
    dialog.close();
    book(r.id);
  };
  dialog.querySelector(".actions").append(btn);
}
function schedule() {
  const data = availableRooms(),
    t = now();
  const axis = Array.from(
    { length: 12 },
    (_, i) => `<time>${clock(i * 60 + 480)}</time>`,
  ).join("");
  const grid = $("#schedule");
  if (!data.length) {
    grid.innerHTML = `<div class="empty">${state.rooms.length ? "没有匹配的会议室" : "此应用还没有会议室"}<button class="secondary">${state.rooms.length ? "重置筛选" : "添加第一间会议室"}</button></div>`;
    grid.querySelector("button").onclick = () =>
      state.rooms.length ? (clearFilters(), schedule()) : addRoom();
    return;
  }
  const rows = data
    .map((r, index) => {
      const items = state.bookings.filter((b) => b.room_id === r.id);
      const slots = Array.from({ length: 24 }, (_, i) => {
        const n = 480 + i * 30,
          occupied = items.some((b) => b.start <= n && b.end > n);
        const off = day < t.day || (day === t.day && n < t.minute) || occupied;
        return `<button class="slot" ${off ? "disabled" : ""} data-index="${index}" data-start="${n}" aria-label="${esc(r.room_name)} ${clock(n)}">${icon("plus")}</button>`;
      }).join("");
      const events = items
        .map(
          (b) =>
            `<button class="event ${b.mine ? "mine" : "busy"} ${b.end - b.start < 60 ? "mini" : ""}" title="${esc(b.subject)} · ${span(b)}" data-booking="${state.bookings.indexOf(b)}" style="left:calc(${(b.start - 480) / 7.2}% + 2px);width:calc(${(b.end - b.start) / 7.2}% - 4px)"><b>${esc(b.subject)}</b><small>${span(b)}</small></button>`,
        )
        .join("");
      return `<div class="row"><button class="room" data-room="${index}">${illustration(state.rooms.indexOf(r))}<span><b>${esc(r.room_name)}</b><small>${esc(r.floor_label)} · ${icon("user", 14)} ${Number(r.capacity)} 人</small></span></button><div class="track">${slots + events}</div></div>`;
    })
    .join("");
  const line =
    t.day === day && t.minute >= 480 && t.minute < 1200
      ? `<div class="live" style="left:calc(var(--left) + (100% - var(--left)) * ${(t.minute - 480) / 720})"></div>`
      : "";
  grid.innerHTML = `<div class="grid"><div class="row axis"><div class="room">会议室（${data.length}）</div><div class="track">${axis}</div></div>${rows + line}</div>`;
  grid
    .querySelectorAll("[data-room]")
    .forEach((el) => (el.onclick = () => roomInfo(data[el.dataset.room])));
  grid
    .querySelectorAll("[data-start]:not(:disabled)")
    .forEach(
      (el) =>
        (el.onclick = () => book(data[el.dataset.index].id, +el.dataset.start)),
    );
  grid
    .querySelectorAll("[data-booking]")
    .forEach(
      (el) => (el.onclick = () => details(state.bookings[el.dataset.booking])),
    );
}
function cards() {
  const rooms = tab === "rooms",
    list = rooms ? state.rooms : state.mine;
  $("#other").innerHTML =
    '<div class="cards">' +
    list
      .map((b, i) => {
        const room = rooms ? b : state.rooms.find((r) => r.id === b.room_id);
        return `<article class="card">${rooms ? illustration(i) : `<div class="meta">${icon("calendar")} ${esc(b.day)} · ${span(b)}</div>`}
    <h3>${esc(rooms ? b.room_name : b.subject)}</h3><div class="meta">${esc(rooms ? room.equipment : room?.room_name)}</div>
    <div class="cardfoot"><span>${rooms ? esc(room.floor_label) + " · " + Number(room.capacity) + " 人" : Number(b.attendees) + " 人参会"}</span><button>${rooms ? "立即预约" : "查看详情"} ${icon("right")}</button></div></article>`;
      })
      .join("") +
    "</div>";
  if (!list.length)
    $("#other").innerHTML =
      '<div class="panel empty">' +
      (rooms ? "暂无会议室，请先添加" : "暂无预约，去看板选择时段吧") +
      "</div>";
  $("#other")
    .querySelectorAll("button")
    .forEach(
      (b, i) =>
        (b.onclick = () => (rooms ? book(list[i].id) : details(list[i]))),
    );
}
document.querySelectorAll("nav button").forEach((btn, i) => {
  btn.innerHTML = icon(["board", "calendar", "door"][i]) + btn.textContent;
  btn.onclick = () => {
    tab = btn.dataset.tab;
    render();
    load(true);
  };
});
$("#glass").innerHTML = icon("search");
$("#refresh").innerHTML = icon("refresh");
$("#refresh").onclick = () => load();
$("#capacity").onchange = $("#search").oninput = schedule;
setInterval(() => {
  if (!dialog.open && !document.hidden && !loading) load(true);
}, 60000);
window.addEventListener("pageshow", (event) => {
  if (event.persisted) location.reload();
});
if (!user) redirectLogin();
else {
  state.name = user.name;
  load();
  window.addEventListener("focus", () => {
    if (!currentUser()) redirectLogin(true);
  });
}
