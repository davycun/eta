export function now() {
  const date = new Date(Date.now() + 8 * 3600000);
  return {
    day: date.toISOString().slice(0, 10),
    minute: date.getUTCHours() * 60 + date.getUTCMinutes(),
  };
}
export function offset(day, n) {
  return new Date(Date.parse(day) + 86400000 * n).toISOString().slice(0, 10);
}
export const clock = (n) =>
  [Math.floor(n / 60), n % 60].map((i) => String(i).padStart(2, "0")).join(":");
export const overlaps = (a, b) =>
  a.room_id === b.room_id &&
  a.day === b.day &&
  a.start < b.end &&
  b.start < a.end;
export function validate(b, room, at = now()) {
  if (!room || b.room_id !== room.id) throw Error("会议室不存在");
  if (
    typeof b.subject !== "string" ||
    !b.subject.trim() ||
    b.subject.length > 60
  )
    throw Error("请填写会议主题（最多 60 字）");
  if (
    !Number.isInteger(b.attendees) ||
    b.attendees < 1 ||
    b.attendees > room.capacity
  )
    throw Error("参会人数超出容量");
  if (
    !/^\d{4}-\d{2}-\d{2}$/.test(b.day) ||
    !Number.isFinite(Date.parse(b.day)) ||
    offset(b.day, 0) !== b.day ||
    b.day < at.day ||
    b.day > offset(at.day, 90) ||
    (b.day === at.day && b.start < at.minute)
  )
    throw Error("请选择未来 90 天内的时段");
  if (
    ![b.start, b.end].every(
      (t) => Number.isInteger(t) && t % 30 === 0 && t >= 480 && t <= 1200,
    ) ||
    b.end <= b.start
  )
    throw Error("请选择 08:00–20:00 之间的有效时段");
}
export function slots(b, key, host) {
  return Array.from({ length: (b.end - b.start) / 30 }, (_, i) => ({
    room_id: b.room_id,
    day: b.day,
    slot: b.start + i * 30,
    booking_key: key,
    subject: b.subject.trim(),
    attendees: b.attendees,
    host,
  }));
}
export function group(rows, userId) {
  const groups = new Map();
  for (const row of rows) {
    const k = row.booking_key,
      slot = Number(row.slot);
    if (!groups.has(k))
      groups.set(k, {
        ...row,
        start: slot,
        end: slot + 30,
        mine: row.creator_id === userId,
      });
    const b = groups.get(k);
    b.start = Math.min(slot, b.start);
    b.end = Math.max(slot + 30, b.end);
  }
  return [...groups.values()].sort(
    (a, b) => a.day.localeCompare(b.day) || a.start - b.start,
  );
}
