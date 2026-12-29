// Modified by VibexC on 2026-12-29 for Hunt Integration.
import * as SteamService from "../../../bindings/TcNo-Acc-Switcher/internal/steam/steamservice.js";
import { pushToast } from "../../stores/toast";
import { formatWailsError } from "../formatWailsError";
import type { SteamAccountRow } from "./types";
import "./huntProfiles.css";

const actions = {
  backup: "Backup userdata",
  load: "Load backup",
  override: "Override userdata",
  import: "Import backup",
  folder: "Open backup folder",
  live: "Open userdata folder",
};
type Action = keyof typeof actions;
const notes = {
  backup: "Save the current live Hunt settings to this account. Only the five most recent backups are kept.",
  load: "Replace the live Hunt settings with the selected backup. Unsaved changes will be lost.",
  override: "Replace this account’s latest backup with the current live Hunt settings. This does not change the live profile.",
  import: "Choose an existing backup folder to add to this account. Only the five most recent backups are kept.",
};

function stamp(key: string) {
  const [, date, time] = key.split("_");
  return new Date(Date.UTC(+date.slice(0,4), +date.slice(4,6)-1, +date.slice(6), +time.slice(0,2), +time.slice(2,4), +time.slice(4))).toLocaleString();
}

function choose(acc: SteamAccountRow, action: keyof typeof notes, names: string[]): Promise<string | null> {
  const dialog = document.createElement("dialog");
  dialog.className = "hunt-profile-dialog";
  const add = (tag: string, text: string) => {
    const node = document.createElement(tag);
    node.textContent = text;
    dialog.append(node);
    return node;
  };
  add("small", "Hunt: Showdown 1896");
  add("h2", actions[action]);
  dialog.setAttribute("aria-label", actions[action]);
  add("strong", acc.displayName?.trim() || acc.personaName?.trim() || acc.accountName || acc.steamId64);
  add("div", acc.steamId64);
  if (!acc.currentSession) add("aside", "This Steam account is inactive. Continuing will not switch accounts.");
  add("p", notes[action]);
  const select = document.createElement("select");
  if (action === "load") {
    select.setAttribute("aria-label", "Backup date and time");
    names.forEach((key, index) => select.add(new Option(stamp(key) + (index === 0 ? "  ·  Latest" : ""), key)));
    dialog.append(select);
  }
  const footer = add("footer", "");
  const cancel = document.createElement("button");
  const apply = document.createElement("button");
  cancel.textContent = "Cancel";
  apply.textContent = action === "import" ? "Choose folder…" : actions[action];
  footer.append(cancel, apply);
  return new Promise((resolve) => {
    cancel.onclick = () => dialog.close();
    apply.onclick = () => dialog.close("apply");
    dialog.onclose = () => {
      dialog.remove();
      resolve(dialog.returnValue === "apply" ? select.value : null);
    };
    document.body.append(dialog);
    dialog.showModal();
    (action === "load" ? select : cancel).focus();
  });
}

export async function huntAction(acc: SteamAccountRow, action: Action) {
  try {
    let key = "";
    if (action !== "folder" && action !== "live") {
      const names = action === "load" || action === "override" ? await SteamService.ListHuntProfiles(acc.steamId64) : [];
      if ((action === "load" || action === "override") && !names.length) {
        throw new Error("No saved Hunt profiles for this account. Use Backup userdata or Import backup first.");
      }
      if (!acc.currentSession || action === "load" || action === "override") {
        const picked = await choose(acc, action, names);
        if (picked === null) return;
        key = picked;
      }
    }
    const done = await SteamService.HuntProfileAction(acc.steamId64, action, key);
    if (!done || action === "folder" || action === "live") return;
    const message = {backup: "Hunt userdata saved.", load: "Hunt backup loaded into the live profile.", override: "Latest Hunt backup replaced.", import: "Hunt backup imported."}[action];
    pushToast({type: "success", message, duration: 5000});
  } catch (e) {
    pushToast({type: "error", message: formatWailsError(e), duration: 8000});
  }
}

