<script setup lang="ts">
import UsersPaginated from "../components/UsersPaginated.vue";
</script>

<template>
    <div class="flex flex-col gap-8">
        <div class="flex flex-col gap-1">
            <h1 class="text-xl font-semibold tracking-tight text-fg sm:text-2xl">Users</h1>
            <p class="text-sm text-fg-muted">Everyone on this server, newest first, and the space each one takes.</p>
        </div>

        <UsersPaginated />
    </div>
</template>
