import { resolveConfig } from "./configuration.js";
import { createClient } from "./eta.js";

const config = resolveConfig(window.ROOM_BOOKING_CONFIG, location.origin);
export const client = createClient(config);
const key = "roomly:" + new URL(".", import.meta.url).pathname;
const target = JSON.stringify(config);

export function currentUser() {
  try {
    const user = JSON.parse(sessionStorage.getItem(key));
    if (
      user?.target === target &&
      user.id &&
      user.token &&
      user.expires > Date.now()
    )
      return user;
  } catch {
    /* 丢弃不可用的本地会话 */
  }
  sessionStorage.removeItem(key);
  return null;
}
export function remember(user) {
  sessionStorage.setItem(key, JSON.stringify({ ...user, target }));
}
export function redirectLogin(expired = false) {
  sessionStorage.removeItem(key);
  document.body.hidden = true;
  location.replace("./login.html" + (expired ? "?expired=1" : ""));
}
export async function signOut(service) {
  sessionStorage.removeItem(key);
  try {
    await service.logout();
  } finally {
    redirectLogin();
  }
}
