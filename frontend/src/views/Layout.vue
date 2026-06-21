<template>
  <el-container class="layout">
    <el-aside width="220px" class="sidebar">
      <div class="logo">
        <el-icon :size="28" color="#fff"><Van /></el-icon>
        <span>班车管理系统</span>
      </div>
      <el-menu
        :default-active="$route.path"
        router
        background-color="#001529"
        text-color="#b9bec7"
        active-text-color="#409EFF">
        <el-menu-item index="/dashboard"><el-icon><DataAnalysis /></el-icon><span>运营总览</span></el-menu-item>
        <el-menu-item index="/routes"><el-icon><Guide /></el-icon><span>线路与班次</span></el-menu-item>
        <el-menu-item index="/vehicles"><el-icon><Van /></el-icon><span>车辆管理</span></el-menu-item>
        <el-menu-item index="/employees"><el-icon><User /></el-icon><span>员工信息</span></el-menu-item>
        <el-menu-item index="/demands"><el-icon><Tickets /></el-icon><span>通勤需求</span></el-menu-item>
        <el-menu-item index="/scheduling"><el-icon><Calendar /></el-icon><span>智能排班</span></el-menu-item>
        <el-menu-item index="/operations"><el-icon><Operation /></el-icon><span>运营管理</span></el-menu-item>
        <el-menu-item index="/statistics"><el-icon><PieChart /></el-icon><span>数据统计</span></el-menu-item>
        <el-menu-item index="/route-planning"><el-icon><Location /></el-icon><span>线路规划辅助</span></el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="breadcrumb">
          <el-icon><House /></el-icon>
          <span>{{ $route.meta.title || '首页' }}</span>
        </div>
        <div class="user-area">
          <span class="username">
            <el-icon><UserFilled /></el-icon>
            {{ auth.username || 'admin' }}
          </span>
          <el-button size="small" @click="handleLogout">退出登录</el-button>
        </div>
      </el-header>
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { Van, DataAnalysis, Guide, User, Tickets, Calendar, Operation, PieChart, Location, House, UserFilled } from '@element-plus/icons-vue'
import { useAuthStore } from '@/store/auth'

const router = useRouter()
const auth = useAuthStore()

function handleLogout() {
  ElMessageBox.confirm('确定要退出登录吗？', '提示', { type: 'warning' })
    .then(() => {
      auth.logout()
      router.push('/login')
    })
    .catch(() => {})
}
</script>

<style scoped>
.layout { height: 100vh; }
.sidebar {
  background: #001529;
  overflow-y: auto;
}
.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  border-bottom: 1px solid #1f3a56;
}
.sidebar :deep(.el-menu) { border-right: none; }
.header {
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}
.breadcrumb {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #606266;
  font-size: 15px;
  font-weight: 500;
}
.user-area { display: flex; align-items: center; gap: 16px; }
.username {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #606266;
  font-size: 14px;
}
.main-content {
  background: #f0f2f5;
  padding: 20px;
  overflow-y: auto;
}
</style>
