import type { RouteRecordRaw } from "vue-router";
import Login from "../../domains/auth/pages/Login.vue";
import { MANAGE_USERS } from "../utils/use_permissions.ts";

declare module "vue-router" {
    interface RouteMeta {
        title?: string;
        hideNavigation?: boolean;
        requiresAuth?: boolean;
        guestOnly?: boolean;
        requiresSignup?: boolean; // open only when the server allows sign up
        emailConfirmed?: boolean;
        permsAny?: string[]; // allow if the user has ANY of these
        permsAll?: string[]; // allow only if the user has ALL of these
    }
}

const routes: RouteRecordRaw[] = [
    {
        path: "/",
        name: "dashboard",
        meta: { title: "Files", requiresAuth: true },
        component: () => import("../../domains/index/Dashboard.vue"),
    },
    {
        path: "/dash",
        name: "dash",
        meta: { title: "Dash", requiresAuth: true },
        component: () => import("../../domains/file/pages/Dash.vue"),
    },
    {
        path: "/recents",
        name: "recents",
        meta: { title: "Recent", requiresAuth: true },
        component: () => import("../../domains/file/pages/Recents.vue"),
    },
    {
        path: "/favorites",
        name: "favorites",
        meta: { title: "Favorites", requiresAuth: true },
        component: () => import("../../domains/file/pages/Favorites.vue"),
    },
    {
        path: "/activity",
        name: "activity",
        meta: { title: "Activity", requiresAuth: true },
        component: () => import("../../domains/file/pages/Activity.vue"),
    },
    {
        path: "/trash",
        name: "trash",
        meta: { title: "Trash", requiresAuth: true },
        component: () => import("../../domains/file/pages/Trash.vue"),
    },
    {
        path: "/users",
        name: "users",
        meta: { title: "Users", requiresAuth: true, permsAny: [MANAGE_USERS] },
        component: () => import("../../domains/user/pages/Users.vue"),
    },
    {
        path: "/settings",
        meta: { title: "Settings", requiresAuth: true },
        component: () => import("../../domains/user/pages/Settings.vue"),
        children: [
            { path: "", name: "settings", redirect: { name: "settings.files" } },
            {
                path: "files",
                name: "settings.files",
                component: () => import("../../domains/user/pages/settings/FilesSettings.vue"),
            },
            {
                path: "account",
                name: "settings.account",
                component: () => import("../../domains/user/pages/settings/AccountSettings.vue"),
            },
        ],
    },
    {
        path: "/login",
        name: "login",
        meta: { title: "Login", guestOnly: true, hideNavigation: true },
        component: Login,
    },
    {
        path: "/signup",
        name: "sign.up",
        meta: { title: "Sign up", guestOnly: true, requiresSignup: true, hideNavigation: true },
        component: () => import("../../domains/auth/pages/SignUp.vue"),
    },
    {
        path: "/forgot-password",
        name: "forgot.password",
        meta: { title: "Forgot password", guestOnly: true, hideNavigation: true },
        component: () => import("../../domains/auth/pages/ForgotPassword.vue"),
    },
    {
        path: "/reset-password",
        name: "reset.password",
        meta: { title: "Reset password", hideNavigation: true },
        component: () => import("../../domains/auth/pages/ResetPassword.vue"),
    },
    {
        path: "/confirm-email",
        name: "confirm.email",
        meta: { title: "Confirm email", hideNavigation: true },
        component: () => import("../../domains/auth/pages/ConfirmEmail.vue"),
    },
    {
        path: "/:pathMatch(.*)*",
        name: "NotFound",
        component: () => import("../../domains/index/NotFound.vue"),
        meta: { title: "Not found" },
    },
];

export default routes;
