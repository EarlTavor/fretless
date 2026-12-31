import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useWailsEvent } from "@shared/wails/useWailsEvent";

const mockUnsubscribe = vi.fn();
const mockOn = vi.fn();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (...args: unknown[]) => mockOn(...args),
  },
}));

describe("useWailsEvent", () => {
  beforeEach(() => {
    mockUnsubscribe.mockReset();
    mockOn.mockReset();
    mockOn.mockReturnValue(mockUnsubscribe);
  });

  it("subscribes on mount and invokes handler with event data", () => {
    const handler = vi.fn();
    renderHook(() => useWailsEvent<{ value: number }>("test:event", handler));

    expect(mockOn).toHaveBeenCalledTimes(1);
    expect(mockOn).toHaveBeenCalledWith("test:event", expect.any(Function));

    const listener = mockOn.mock.calls[0]?.[1] as (event: {
      data: { value: number };
    }) => void;
    act(() => {
      listener({ data: { value: 42 } });
    });

    expect(handler).toHaveBeenCalledWith({ value: 42 });
  });

  it("calls unsubscribe on unmount", () => {
    const { unmount } = renderHook(() =>
      useWailsEvent<string>("test:cleanup", vi.fn())
    );

    expect(mockUnsubscribe).not.toHaveBeenCalled();
    unmount();
    expect(mockUnsubscribe).toHaveBeenCalledTimes(1);
  });

  it("uses the latest handler without resubscribing", () => {
    const first = vi.fn();
    const second = vi.fn();

    const { rerender } = renderHook(
      ({ cb }) => useWailsEvent<string>("test:latest", cb),
      { initialProps: { cb: first } }
    );

    rerender({ cb: second });

    expect(mockOn).toHaveBeenCalledTimes(1);
    const listener = mockOn.mock.calls[0]?.[1] as (event: {
      data: string;
    }) => void;
    act(() => {
      listener({ data: "hello" });
    });

    expect(first).not.toHaveBeenCalled();
    expect(second).toHaveBeenCalledWith("hello");
  });
});
