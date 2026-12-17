import { test } from "node:test";
import assert from "node:assert/strict";
import { group, validate, slots, overlaps, offset } from "../public/model.js";
const day = "2026-12-31",
  now = { day, minute: 500 };
const room = { id: "r1", capacity: 6 };
const b = {
  room_id: "r1",
  day,
  subject: "评审",
  attendees: 4,
  start: 510,
  end: 600,
};
test("half-open booking intervals, isolated by room and date", () => {
  assert.equal(overlaps(b, { ...b, start: 600, end: 630 }), false);
  assert.equal(overlaps(b, { ...b, start: 570, end: 630 }), true);
  assert.equal(overlaps(b, { ...b, room_id: "r2" }), false);
  assert.equal(overlaps(b, { ...b, day: offset(day, 1) }), false);
  assert.equal(offset(day, 1), "2027-01-01");
});
test("time grid, calendar, capacity and nonempty title", () => {
  validate(b, room, now);
  for (const patch of [
    { attendees: 7 },
    { attendees: 0 },
    { start: 480 },
    { start: 512 },
    { end: 1230 },
    { end: 510 },
    { day: offset(day, 91) },
    { subject: " " },
  ])
    assert.throws(() => validate({ ...b, ...patch }, room, now));
});
test("one meeting uses three unique slots and groups back by booking key", () => {
  const rows = slots(b, "k", "赵").map((row) => ({ ...row, creator_id: "u" }));
  assert.deepEqual(
    rows.map((r) => r.slot),
    [510, 540, 570],
  );
  const [result] = group(rows.reverse(), "u");
  assert.equal(result.start, 510);
  assert.equal(result.end, 600);
  assert.equal(result.mine, true);
  assert.equal(group(rows, "v")[0].mine, false);
});
