import { slots, group, validate, overlaps, now } from "./model.js";

const tables = {
  rooms: {
    code: "meeting_room",
    columns: ["room_name", "floor_label", "capacity", "equipment"],
  },
  bookings: {
    code: "meeting_slot",
    columns: [
      "room_id",
      "day",
      "slot",
      "booking_key",
      "subject",
      "host",
      "attendees",
    ],
  },
};

export function createClient({ base, appId }, request = fetch) {
  const eq = (column, value) => ({ column, operator: "=", value });
  async function post(path, body, token) {
    const res = await request(base + path, {
      method: "POST",
      credentials: "omit",
      redirect: "error",
      signal: AbortSignal.timeout(16000),
      headers: {
        "Content-Type": "application/json",
        ...(appId ? { "X-App-Id": appId } : {}),
        ...(token ? { Authorization: token } : {}),
      },
      body: JSON.stringify(body),
    });
    const data = await res.json().catch(() => null);
    if (!res.ok || data?.success !== true) {
      const unauthorized = res.status === 401 || String(data?.code) === "401";
      const err = Error(
        path === "/oauth2/login"
          ? "登录失败，请检查账号及应用权限"
          : unauthorized
            ? "会话已失效，请重新登录"
            : "Eta 操作失败，请检查权限或刷新后重试",
      );
      err.status = unauthorized ? 401 : 400;
      throw err;
    }
    return data.result;
  }
  async function login(username, password) {
    const s = await post("/oauth2/login", {
      username,
      password,
      ...(appId ? { app_id: appId } : {}),
    });
    if (
      !s?.authorization ||
      (appId && s.data?.app?.id !== appId) ||
      !s.data?.user?.id
    )
      throw Error("登录应用与预约系统不匹配");
    const { id, name, account } = s.data.user;
    return {
      id,
      name: name || account,
      token: s.authorization,
      expires: Date.now() + 1000 * (s.expires_in || 3600),
    };
  }
  function eta(user) {
    const call = (k, method, body) =>
      post("/data/" + tables[k].code + "/" + method, body, user.token);
    async function query(k, filters = []) {
      const out = [];
      for (let page = 1; ; page++) {
        const r = await call(k, "query", {
          columns: ["id", "updated_at", "creator_id", ...tables[k].columns],
          order_by: [{ column: "id", asc: true }],
          filters,
          page_num: page,
          page_size: 100,
          auto_count: true,
        });
        if (!Array.isArray(r?.data)) throw Error("查询结果不完整");
        out.push(...r.data);
        if (out.length >= (r.total ?? 0)) return out;
        if (!r.data.length || page >= 100) throw Error("结果过多，请缩小范围");
      }
    }
    const rooms = () => query("rooms");
    const dayRows = (day) => query("bookings", [eq("day", day)]);
    async function remove(k, rows) {
      if (!rows.length || rows.some((r) => !r.id || !r.updated_at))
        throw Error("记录已变化，请刷新");
      const result = await call(k, "delete", {
        data: rows.map(({ id, updated_at }) => ({ id, updated_at })),
      });
      if (result?.rows_affected !== rows.length)
        throw Error("记录已变化，请刷新确认");
    }
    return {
      rooms,
      dayRows,
      remove,
      logout: () => post("/oauth2/logout", {}, user.token),
      async addRoom({ room_name, floor_label, capacity, equipment }) {
        if (
          ![room_name, floor_label, equipment].every(
            (v) => typeof v === "string" && v.trim() && v.length <= 60,
          ) ||
          !Number.isInteger(capacity) ||
          capacity < 1 ||
          capacity > 500
        )
          throw Error("请检查会议室信息");
        await call("rooms", "create", {
          data: [
            { room_name: room_name.trim(), floor_label, capacity, equipment },
          ],
        });
      },
      async view(day) {
        const [list, rows, mine] = await Promise.all([
          rooms(),
          dayRows(day),
          query("bookings", [
            eq("creator_id", user.id),
            { column: "day", operator: ">=", value: now().day },
          ]),
        ]);
        return {
          rooms: list,
          bookings: group(rows, user.id),
          mine: group(mine, user.id),
          name: user.name,
        };
      },
      async book(b) {
        const room = (await rooms()).find((r) => r.id === b.room_id);
        validate(b, room);
        const occupied = async () =>
          group(await dayRows(b.day), user.id).some((row) => overlaps(row, b));
        const conflict = "时段已被占用，请刷新后选择其他时间";
        if (await occupied()) throw Error(conflict);
        const key = crypto.randomUUID();
        try {
          await call("bookings", "create", { data: slots(b, key, user.name) });
        } catch (err) {
          if (err.status && (await occupied())) throw Error(conflict);
          throw err;
        }
        return key;
      },
      async cancel(key) {
        if (!key) throw Error("预约编号缺失");
        const rows = await query("bookings", [eq("booking_key", key)]);
        if (!rows.length || rows.some((r) => r.creator_id !== user.id))
          throw Error("只可取消自己的预约");
        await remove("bookings", rows);
      },
    };
  }

  return { login, eta };
}
