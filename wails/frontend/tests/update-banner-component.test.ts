import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, waitFor } from "@testing-library/svelte";
import { UPDATE_STATE, UPDATE_DISMISSED_STORAGE_KEY, type UpdateStatus } from "../src/lib/services/updateBanner";

const backend = vi.hoisted(() => ({
  status: { state: "idle", version: "", message: "" } as UpdateStatus,
  startUpdate: vi.fn(),
  finishUpdate: vi.fn(),
  listener: null as null | ((s: UpdateStatus) => void),
}));

vi.mock("../wailsjs/go/main/App", () => ({
  UpdateStatus: () => Promise.resolve(backend.status),
  StartUpdate: () => {
    backend.startUpdate();
    return Promise.resolve();
  },
  FinishUpdate: () => {
    backend.finishUpdate();
    return Promise.resolve();
  },
}));

vi.mock("../wailsjs/runtime/runtime", () => ({
  EventsOn: (_name: string, cb: (s: UpdateStatus) => void) => {
    backend.listener = cb;
    return () => {};
  },
}));

import UpdateBanner from "../src/lib/components/UpdateBanner.svelte";
import { updateState } from "../src/lib/stores/update.svelte";

beforeEach(() => {
  localStorage.clear();
  backend.startUpdate.mockClear();
  backend.finishUpdate.mockClear();
  backend.listener = null;
  backend.status = { state: UPDATE_STATE.available, version: "0.9.0", message: "" };
  updateState.reset();
});

describe("UpdateBanner", () => {
  it("shows nothing when no update is on offer", async () => {
    backend.status = { state: UPDATE_STATE.idle, version: "", message: "" };
    const { queryByRole } = render(UpdateBanner);
    await updateState.init();
    expect(queryByRole("status")).toBeNull();
  });

  it("starts the install when the reader clicks Update", async () => {
    const { findByText } = render(UpdateBanner);
    await updateState.init();
    await fireEvent.click(await findByText("Update"));
    expect(backend.startUpdate).toHaveBeenCalledTimes(1);
  });

  it("hides the banner and remembers the version on Not now", async () => {
    const { findByText, queryByRole } = render(UpdateBanner);
    await updateState.init();
    await fireEvent.click(await findByText("Not now"));
    await waitFor(() => expect(queryByRole("status")).toBeNull());
    expect(localStorage.getItem(UPDATE_DISMISSED_STORAGE_KEY)).toBe("0.9.0");
  });

  it("stays hidden on the next launch for a dismissed version", async () => {
    localStorage.setItem(UPDATE_DISMISSED_STORAGE_KEY, "0.9.0");
    updateState.reset();
    const { queryByRole } = render(UpdateBanner);
    await updateState.init();
    expect(queryByRole("status")).toBeNull();
  });

  it("follows status changes pushed by the backend", async () => {
    const { findByText } = render(UpdateBanner);
    await updateState.init();
    backend.listener?.({ state: UPDATE_STATE.ready, version: "0.9.0", message: "" });
    await fireEvent.click(await findByText("Restart to finish"));
    expect(backend.finishUpdate).toHaveBeenCalledTimes(1);
  });

  it("retries the install from Try again", async () => {
    backend.status = { state: UPDATE_STATE.failed, version: "0.9.0", message: "boom" };
    const { findByText } = render(UpdateBanner);
    await updateState.init();
    await fireEvent.click(await findByText("Try again"));
    expect(backend.startUpdate).toHaveBeenCalledTimes(1);
  });

  it("stays idle when the backend is unavailable (browser or test)", async () => {
    backend.status = undefined as never;
    const { queryByRole } = render(UpdateBanner);
    await expect(updateState.init()).resolves.toBeUndefined();
    expect(queryByRole("status")).toBeNull();
  });
});
