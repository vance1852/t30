import { createRouter, createWebHashHistory } from "vue-router";
import { useAuthStore } from "@/store/auth";

const routes = [
  {
    path: "/login",
    name: "Login",
    component: () => import("@/views/Login.vue"),
    meta: { public: true },
  },
  {
    path: "/",
    component: () => import("@/views/Layout.vue"),
    redirect: "/dashboard",
    children: [
      {
        path: "dashboard",
        name: "Dashboard",
        component: () => import("@/views/Dashboard.vue"),
        meta: { title: "运营总览" },
      },
      {
        path: "routes",
        name: "Routes",
        component: () => import("@/views/Routes.vue"),
        meta: { title: "线路与班次" },
      },
      {
        path: "vehicles",
        name: "Vehicles",
        component: () => import("@/views/Vehicles.vue"),
        meta: { title: "车辆管理" },
      },
      {
        path: "employees",
        name: "Employees",
        component: () => import("@/views/Employees.vue"),
        meta: { title: "员工信息" },
      },
      {
        path: "demands",
        name: "Demands",
        component: () => import("@/views/Demands.vue"),
        meta: { title: "通勤需求" },
      },
      {
        path: "scheduling",
        name: "Scheduling",
        component: () => import("@/views/Scheduling.vue"),
        meta: { title: "智能排班" },
      },
      {
        path: "operations",
        name: "Operations",
        component: () => import("@/views/Operations.vue"),
        meta: { title: "运营管理" },
      },
      {
        path: "statistics",
        name: "Statistics",
        component: () => import("@/views/Statistics.vue"),
        meta: { title: "数据统计" },
      },
      {
        path: "route-planning",
        name: "RoutePlanning",
        component: () => import("@/views/RoutePlanning.vue"),
        meta: { title: "线路规划辅助" },
      },
    ],
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes,
});

router.beforeEach((to, from, next) => {
  const auth = useAuthStore();
  if (to.meta.public) {
    next();
  } else if (!auth.token) {
    next({ path: "/login" });
  } else {
    next();
  }
});

export default router;
