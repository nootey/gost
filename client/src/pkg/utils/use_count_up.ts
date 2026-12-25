import { onUnmounted, ref, watch } from "vue";
import { prefersReducedMotion } from "./motion.ts";
import type { Ref } from "vue";

const DURATION_MS = 900;

// Returns a number that runs to the source value each time the source changes.
export function useCountUp(source: () => number): Ref<number> {
    const shown = ref<number>(0);
    let frame = 0;

    function run(target: number): void {
        cancelAnimationFrame(frame);
        if (prefersReducedMotion()) {
            shown.value = target;
            return;
        }

        const from = shown.value;
        const start = performance.now();
        const step = (now: number): void => {
            const progress = Math.min(Math.max(now - start, 0) / DURATION_MS, 1);
            shown.value = from + (target - from) * (1 - (1 - progress) ** 4);
            if (progress < 1) frame = requestAnimationFrame(step);
        };
        frame = requestAnimationFrame(step);
    }

    watch(source, run, { immediate: true });
    onUnmounted(() => cancelAnimationFrame(frame));

    return shown;
}
