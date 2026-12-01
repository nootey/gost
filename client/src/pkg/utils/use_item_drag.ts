import { onBeforeUnmount, ref, shallowRef } from "vue";
import type { Ref, ShallowRef } from "vue";

// A press becomes a drag once the pointer moves this far with the button down. A shorter press stays a click.
const DRAG_THRESHOLD_PX = 5;

const EDGE_ZONE_PX = 72;
const EDGE_MAX_SPEED_PX = 20;

// A press on one of these keeps its own meaning, such as a row checkbox or the row menu button.
const CONTROLS = "button, input, select, textarea";

// A drop target names its folder in data-drop-folder: an id, or HOME_FOLDER for the top level. The target under the
// pointer gets data-drop-over, and its data-drop-over: classes style it.
export const HOME_FOLDER = "home";
const TARGET_SELECTOR = "[data-drop-folder]";
const OVER_ATTRIBUTE = "data-drop-over";

// While a drag runs, no text on the page gets selected and every element shows the grabbing cursor.
const DRAGGING_PAGE = ["select-none", "[&_*]:cursor-grabbing!"];

// How the last drag ended. A drop on a folder moves the items. A release anywhere else, Esc or a lost window puts them
// back.
export type DragEnd = "drop" | "cancel";

export interface Point {
    x: number;
    y: number;
}

export interface ItemDrag<T> {
    lifted: ShallowRef<T[]>;
    dragged: ShallowRef<T[]>;
    pointer: Ref<Point>;
    end: Ref<DragEnd>;
    press: (event: PointerEvent, items: T[]) => void;
}

type Phase = "idle" | "pressed" | "dragging" | "canceled";

// useItemDrag lets the mouse drag items onto a folder. A press with the main button on a row calls press, and the drag
// begins once the pointer moves. Touch is left out, because there a drag fights with scrolling.
export function useItemDrag<T extends { id: number }>(
    move: (items: T[], folderId: number | null) => Promise<void>,
): ItemDrag<T> {
    // lifted holds the items in hand, for the ghost card. dragged holds the rows that fade. They stay faded until the
    // move finishes, so they do not flash back before the list reloads.
    const lifted = shallowRef<T[]>([]);
    const dragged = shallowRef<T[]>([]);
    const pointer = ref<Point>({ x: 0, y: 0 });
    const end = ref<DragEnd>("drop");

    let phase: Phase = "idle";
    let pressed: T[] = [];
    let pressedRow: Element | null = null;
    let pointerId = 0;
    let start: Point = { x: 0, y: 0 };
    let target: HTMLElement | null = null;
    let frame = 0;

    // A new drag waits until the move of the last one finishes.
    function press(event: PointerEvent, items: T[]): void {
        if (event.pointerType !== "mouse" || event.button !== 0 || items.length === 0) return;
        if (phase !== "idle" || dragged.value.length > 0) return;
        if (event.target instanceof Element && event.target.closest(CONTROLS)) return;

        phase = "pressed";
        pressed = items;
        pressedRow = event.currentTarget as Element;
        pointerId = event.pointerId;
        start = { x: event.clientX, y: event.clientY };
        window.addEventListener("pointermove", onMove);
        window.addEventListener("pointerup", onUp);
        window.addEventListener("pointercancel", onLost);
        window.addEventListener("blur", onLost);
        window.addEventListener("keydown", onKeydown);
        // A press on a link would start the browser's own drag, and that ends the pointer events.
        window.addEventListener("dragstart", preventDefault, true);
    }

    // After Esc the ghost card slides back to the start, so the pointer no longer moves it.
    function onMove(event: PointerEvent): void {
        if (phase === "canceled") return;
        pointer.value = { x: event.clientX, y: event.clientY };
        if (phase === "pressed" && Math.hypot(event.clientX - start.x, event.clientY - start.y) >= DRAG_THRESHOLD_PX) {
            lift();
        }
    }

    // Pointer capture keeps hover styles off the rows the pointer crosses, and the release still comes when it
    // happens outside the window. The press focused the link under it, and a key such as Esc would then show its
    // focus ring, so the focus leaves the row.
    function lift(): void {
        phase = "dragging";
        end.value = "drop";
        lifted.value = pressed;
        dragged.value = pressed;
        if (pressedRow?.isConnected) pressedRow.setPointerCapture(pointerId);
        if (document.activeElement instanceof HTMLElement && pressedRow?.contains(document.activeElement)) {
            document.activeElement.blur();
        }
        window.getSelection()?.removeAllRanges();
        document.documentElement.classList.add(...DRAGGING_PAGE);
        frame = requestAnimationFrame(tick);
    }

    // Each frame scrolls the page near an edge and finds the folder under the pointer. A scroll moves the page under a
    // pointer that stands still, so this runs every frame, not only on a move.
    function tick(): void {
        window.scrollBy(0, edgeSpeed(pointer.value.y));
        setTarget(targetAt(pointer.value.x, pointer.value.y));
        frame = requestAnimationFrame(tick);
    }

    function targetAt(x: number, y: number): HTMLElement | null {
        const found = document.elementFromPoint(x, y)?.closest<HTMLElement>(TARGET_SELECTOR) ?? null;
        if (found && lifted.value.some((item) => item.id === folderOf(found))) return null;
        return found;
    }

    function setTarget(next: HTMLElement | null): void {
        if (next === target) return;
        target?.removeAttribute(OVER_ATTRIBUTE);
        next?.setAttribute(OVER_ATTRIBUTE, "");
        target = next;
    }

    function onUp(event: PointerEvent): void {
        if (phase !== "pressed") swallowNextClick();
        if (phase === "dragging") {
            setTarget(targetAt(event.clientX, event.clientY));
            if (target) void drop(target);
            else putBack();
        }
        finish();
    }

    // Esc puts the items back at once. The press still ends on the release, and the click after it stays swallowed.
    function onKeydown(event: KeyboardEvent): void {
        if (event.key !== "Escape" || phase !== "dragging") return;
        event.preventDefault();
        putBack();
        phase = "canceled";
    }

    // A lost window or a cancelled pointer may never send the release, so the press ends here.
    function onLost(): void {
        if (phase === "dragging") putBack();
        finish();
    }

    async function drop(folder: HTMLElement): Promise<void> {
        const items = lifted.value;
        end.value = "drop";
        lifted.value = [];
        stopDragging();
        try {
            await move(items, folderOf(folder));
        } finally {
            dragged.value = [];
        }
    }

    function putBack(): void {
        end.value = "cancel";
        pointer.value = start;
        lifted.value = [];
        dragged.value = [];
        stopDragging();
    }

    function stopDragging(): void {
        cancelAnimationFrame(frame);
        setTarget(null);
        document.documentElement.classList.remove(...DRAGGING_PAGE);
    }

    function finish(): void {
        phase = "idle";
        pressed = [];
        pressedRow = null;
        window.removeEventListener("pointermove", onMove);
        window.removeEventListener("pointerup", onUp);
        window.removeEventListener("pointercancel", onLost);
        window.removeEventListener("blur", onLost);
        window.removeEventListener("keydown", onKeydown);
        window.removeEventListener("dragstart", preventDefault, true);
    }

    onBeforeUnmount(onLost);

    return { lifted, dragged, pointer, end, press };
}

function folderOf(target: HTMLElement): number | null {
    const value = target.dataset.dropFolder;
    if (value === HOME_FOLDER) return null;
    return Number(value);
}

// edgeSpeed gives how far the page scrolls in one frame for a pointer at height y: up near the top, down near the
// bottom, faster closer to the edge. With pointer capture, y can be outside the window.
function edgeSpeed(y: number): number {
    const intoTop = EDGE_ZONE_PX - y;
    const intoBottom = y - (window.innerHeight - EDGE_ZONE_PX);
    const depth = Math.min(Math.max(intoTop, intoBottom, 0) / EDGE_ZONE_PX, 1);
    const speed = Math.ceil(depth * EDGE_MAX_SPEED_PX);
    if (intoTop > 0) return -speed;
    return speed;
}

// After a drag the browser still sends a click to the element where the press and release met, such as a name link.
// That click must not open anything. It comes in the same task as the release, so a zero timeout removes the guard.
function swallowNextClick(): void {
    const swallow = (event: MouseEvent): void => {
        event.preventDefault();
        event.stopPropagation();
    };
    window.addEventListener("click", swallow, { capture: true, once: true });
    setTimeout(() => window.removeEventListener("click", swallow, true), 0);
}

function preventDefault(event: Event): void {
    event.preventDefault();
}
