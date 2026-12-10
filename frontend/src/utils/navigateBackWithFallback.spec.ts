import { describe, expect, it, vi } from "vitest";
import { navigateBackWithFallback } from "./navigateBackWithFallback";

describe("navigateBackWithFallback", () => {
  it("uses router.back when history back is a non-empty string", () => {
    const back = vi.fn();
    const push = vi.fn();
    vi.spyOn(window.history, "state", "get").mockReturnValue({
      back: "/activity",
    });
    navigateBackWithFallback({ back, push } as never, { name: "activity" });
    expect(back).toHaveBeenCalled();
    expect(push).not.toHaveBeenCalled();
  });

  it("falls back to push when back is not a string", () => {
    const back = vi.fn();
    const push = vi.fn();
    vi.spyOn(window.history, "state", "get").mockReturnValue({ back: 1 });
    navigateBackWithFallback({ back, push } as never, { name: "activity" });
    expect(back).not.toHaveBeenCalled();
    expect(push).toHaveBeenCalledWith({ name: "activity" });
  });
});
