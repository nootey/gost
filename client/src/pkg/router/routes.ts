import type { RouteRecordRaw } from "vue-router";
import NotFound from "../../domains/index/NotFound.vue";
import Dashboard from "../../domains/index/Dashboard.vue";
import Trash from "../../domains/file/pages/Trash.vue";
import Dash from "../../domains/file/pages/Dash.vue";
import Favorites from "../../domains/file/pages/Favorites.vue";
import Recents from "../../domains/file/pages/Recents.vue";
import Activity from "../../domains/file/pages/Activity.vue";
import Settings from "../../domains/user/pages/Settings.vue";
import Users from "../../domains/user/pages/Users.vue";
import FilesSettings from "../../domains/user/pages/settings/FilesSettings.vue";
import AccountSettings from "../../domains/user/pages/settings/AccountSettings.vue";
import Login from "../../domains/auth/pages/Login.vue";
import SignUp from "../../domains/auth/pages/SignUp.vue";
import ForgotPassword from "../../domains/auth/pages/ForgotPassword.vue";
import ResetPassword from "../../domains/auth/pages/ResetPassword.vue";
import ConfirmEmail from "../../domains/auth/pages/ConfirmEmail.vue";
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
        component: Dashboard,
    },
    {
        path: "/dash",
        name: "dash",
        meta: { title: "Dash", requiresAuth: true },
        component: Dash,
    },
    {
        path: "/recents",
        name: "recents",
        meta: { title: "Recent", requiresAuth: true },
        component: Recents,
    },
    {
        path: "/favorites",
        name: "favorites",
        meta: { title: "Favorites", requiresAuth: true },
        component: Favorites,
    },
    {
        path: "/activity",
        name: "activity",
        meta: { title: "Activity", requiresAuth: true },
        component: Activity,
    },
    {
        path: "/trash",
        name: "trash",
        meta: { title: "Trash", requiresAuth: true },
        component: Trash,
    },
    {
        path: "/users",
        name: "users",
        meta: { title: "Users", requiresAuth: true, permsAny: [MANAGE_USERS] },
        component: Users,
    },
    {
        path: "/settings",
        meta: { title: "Settings", requiresAuth: true },
        component: Settings,
        children: [
            { path: "", name: "settings", redirect: { name: "settings.files" } },
            { path: "files", name: "settings.files", component: FilesSettings },
            { path: "account", name: "settings.account", component: AccountSettings },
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
        component: SignUp,
    },
    {
        path: "/forgot-password",
        name: "forgot.password",
        meta: { title: "Forgot password", guestOnly: true, hideNavigation: true },
        component: ForgotPassword,
    },
    {
        path: "/reset-password",
        name: "reset.password",
        meta: { title: "Reset password", hideNavigation: true },
        component: ResetPassword,
    },
    {
        path: "/confirm-email",
        name: "confirm.email",
        meta: { title: "Confirm email", hideNavigation: true },
        component: ConfirmEmail,
    },
    {
        path: "/:pathMatch(.*)*",
        name: "NotFound",
        component: NotFound,
        meta: { title: "Not found" },
    },
];

export default routes;
