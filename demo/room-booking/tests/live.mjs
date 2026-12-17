import { createClient } from "../public/eta.js";
import { now, offset } from "../public/model.js";
import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
if (process.env.ETA_LIVE_TEST !== "yes")
  throw Error("Explicit live test opt-in required");
if (!process.env.ETA_API_URL || !process.env.ETA_APP_ID)
  throw Error("Select a test service and app");
const { login, eta } = createClient({
  base: process.env.ETA_API_URL.replace(/\/+$/, ""),
  appId: process.env.ETA_APP_ID,
});
const u = await login(process.env.ETA_USERNAME, process.env.ETA_PASSWORD);
const svc = eta(u);
const room_name = "联调-" + randomUUID().slice(0, 12);
const day = offset(now().day, 3);
let room;
try {
  await svc.addRoom({
    room_name,
    floor_label: "1F",
    capacity: 6,
    equipment: "白板",
  });
  room = (await svc.rooms()).find((r) => r.room_name === room_name);
  assert.ok(room?.id, "test room not returned");
  const a = {
    day,
    room_id: room.id,
    subject: room_name,
    attendees: 4,
    start: 600,
    end: 660,
  };
  const results = await Promise.allSettled([
    svc.book(a),
    svc.book({ ...a, start: 630, end: 690 }),
  ]);
  console.log(
    "overlap",
    results.map((r) => (r.status === "fulfilled" ? "saved" : r.reason.message)),
  );
  const view = await svc.view(day);
  assert.equal(results.filter((r) => r.status === "fulfilled").length, 1);
  assert.equal(view.mine.filter((b) => b.room_id === room.id).length, 1);
  assert.equal(
    (await svc.dayRows(day)).filter((b) => b.room_id === room.id).length,
    2,
  );
  await svc.cancel(view.mine.find((b) => b.room_id === room.id).booking_key);
  await svc.book(a);
  console.log("cancel and rebook OK");
} finally {
  room ??= (await svc.rooms()).find((r) => r.room_name === room_name);
  if (room) {
    const rows = (await svc.dayRows(day)).filter(
      (b) => b.room_id === room.id && b.subject === room_name,
    );
    if (rows.length) await svc.remove("bookings", rows);
    await svc.remove("rooms", [room]);
    assert.ok(!(await svc.rooms()).some((r) => r.id === room.id));
    assert.ok(!(await svc.dayRows(day)).some((b) => b.room_id === room.id));
    console.log("cleanup OK");
  }
  await svc.logout();
}
