import { computed, onBeforeUnmount, onMounted, shallowRef, useTemplateRef } from "vue";
import type { ComputedRef, ShallowRef, Ref } from "vue";
import type { DataTableRowContextMenuEvent } from "primevue/datatable";

// ContextMenu.show opens the menu at the event's page position. Of the event it reads only that position and these
// two methods.
type MenuOpening = Pick<MouseEvent, "pageX" | "pageY" | "preventDefault" | "stopPropagation">;

export interface RowMenu<T> {
    menuTarget: ShallowRef<T | undefined>;
    menuTargets: ComputedRef<T[]>;
    showMenu: (event: DataTableRowContextMenuEvent) => void;
    openMenu: (event: MouseEvent, row: T) => void;
}

// menuKey is the template ref of the ContextMenu. The menu opens on a right-click, or from a menu button, because a
// phone has no right-click. On a selected row it acts on the whole selection. On any other row it acts on that row only.
export function useRowMenu<T extends { id: number }>(selection: Ref<T[]>, menuKey: string): RowMenu<T> {
    const menu = useTemplateRef<{ show: (event: Event | MenuOpening) => void }>(menuKey);
    const menuTarget = shallowRef<T | undefined>();

    const menuTargets = computed<T[]>(() => {
        const row = menuTarget.value;
        if (!row) return [];
        if (selection.value.some((item) => item.id === row.id)) return selection.value;
        return [row];
    });

    function showMenu(event: DataTableRowContextMenuEvent): void {
        menu.value?.show(event.originalEvent);
    }

    // The menu hides itself on any click outside it, and clears its target before the button's click handler runs. So
    // each click first notes the row the menu is open on, and a click on that row's button only closes the menu.
    let openRow: T | undefined;

    function noteOpenRow(): void {
        openRow = menuTarget.value;
    }

    // The menu opens below the button, because a key press on a button has no pointer position.
    function openMenu(event: MouseEvent, row: T): void {
        if (openRow?.id === row.id) return;
        const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
        menuTarget.value = row;
        menu.value?.show({
            pageX: box.right + window.scrollX,
            pageY: box.bottom + window.scrollY,
            preventDefault: () => event.preventDefault(),
            stopPropagation: () => event.stopPropagation(),
        });
    }

    // The capture phase on window runs before the menu's own listener on document.
    onMounted(() => window.addEventListener("click", noteOpenRow, true));
    onBeforeUnmount(() => window.removeEventListener("click", noteOpenRow, true));

    return { menuTarget, menuTargets, showMenu, openMenu };
}
