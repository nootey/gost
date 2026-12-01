<script setup lang="ts">
import { computed } from "vue";
import { useSettingsStore } from "../../../pkg/stores/settings_store.ts";
import { shownName } from "../../../pkg/utils/item_view.ts";
import ItemIcon from "./ItemIcon.vue";
import type { DragEnd, Point } from "../../../pkg/utils/use_item_drag.ts";
import type { StoredFile } from "../models.ts";

const LEAVE_CLASSES: Record<DragEnd, string> = {
    drop: "scale-50 opacity-0",
    cancel: "opacity-0",
};

// The card that follows the pointer while items are dragged. It shows the first item, and a stack with a count for
// more. It leaves when items empties: it shrinks into the folder on a drop, and slides back and fades on a cancel.
const props = defineProps<{ items: StoredFile[]; pointer: Point; end: DragEnd }>();

const settingsStore = useSettingsStore();

const first = computed<StoredFile | undefined>(() => props.items[0]);
const returning = computed<boolean>(() => props.end === "cancel" && props.items.length === 0);
</script>

<template>
    <Teleport to="body">
        <!-- The position follows the pointer, so it is an inline transform. The card scales from its top-left corner,
             next to the pointer. -->
        <div
            class="pointer-events-none fixed top-0 left-0 z-50"
            :class="{ 'transition-transform duration-200 ease-out motion-reduce:transition-none': returning }"
            :style="{ transform: `translate3d(${pointer.x}px, ${pointer.y}px, 0)` }"
        >
            <Transition
                enter-from-class="scale-75 opacity-0"
                enter-active-class="transition duration-150 ease-out motion-reduce:transition-none"
                leave-active-class="transition duration-200 ease-in motion-reduce:transition-none"
                :leave-to-class="LEAVE_CLASSES[end]"
            >
                <div v-if="first" class="mt-3 ml-4 origin-top-left">
                    <div class="relative -rotate-2">
                        <div
                            v-if="items.length > 2"
                            class="absolute inset-0 translate-x-2 translate-y-2 rotate-6 rounded-xl border border-edge bg-panel shadow-md"
                        />
                        <div
                            v-if="items.length > 1"
                            class="absolute inset-0 translate-x-1 translate-y-1 rotate-3 rounded-xl border border-edge bg-panel shadow-md"
                        />
                        <div
                            class="relative flex max-w-72 items-center gap-2.5 rounded-xl border border-edge bg-panel py-2 pr-4 pl-2 shadow-xl"
                        >
                            <ItemIcon :item="first" />
                            <span class="truncate text-sm font-medium text-fg">
                                {{ shownName(first, settingsStore.settings.show_extensions) }}
                            </span>
                        </div>
                        <Badge
                            v-if="items.length > 1"
                            :value="items.length"
                            class="absolute -top-2 -right-2 tabular-nums"
                        />
                    </div>
                </div>
            </Transition>
        </div>
    </Teleport>
</template>
