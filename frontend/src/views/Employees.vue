<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">员工信息</h2>
      <div style="display:flex; gap:10px">
        <el-input v-model="keyword" placeholder="搜索姓名/工号/部门" clearable style="width:240px" :prefix-icon="Search" />
        <el-button type="primary" @click="showDialog()">新增员工</el-button>
      </div>
    </div>
    <el-card shadow="never">
      <el-table :data="filtered" size="default">
        <el-table-column prop="employeeNo" label="工号" width="120" />
        <el-table-column label="姓名" width="120">
          <template #default="{row}">
            <div style="display:flex; align-items:center; gap:8px">
              <el-avatar :size="28" style="background:#409EFF">{{ row.name?.[0] }}</el-avatar>
              <span>{{ row.name }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="department" label="部门" width="120" />
        <el-table-column prop="phone" label="电话" width="150" />
        <el-table-column prop="homeAddress" label="家庭住址" />
        <el-table-column label="位置" width="160">
          <template #default="{row}">
            <span v-if="row.homeLat">{{ row.homeLat.toFixed(4) }}, {{ row.homeLng.toFixed(4) }}</span>
            <span v-else style="color:#c0c4cc">未设置</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{row}">
            <el-button size="small" link type="primary" @click="showDialog(row)">编辑</el-button>
            <el-button size="small" link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑员工' : '新增员工'" width="600px">
      <el-form :model="form" label-width="100px">
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="姓名"><el-input v-model="form.name" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="工号"><el-input v-model="form.employeeNo" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="部门"><el-input v-model="form.department" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="电话"><el-input v-model="form.phone" /></el-form-item></el-col>
          <el-col :span="24"><el-form-item label="家庭住址"><el-input v-model="form.homeAddress" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="纬度"><el-input-number v-model="form.homeLat" :precision="6" :step="0.0001" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="经度"><el-input-number v-model="form.homeLng" :precision="6" :step="0.0001" style="width:100%" /></el-form-item></el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible=false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import api from '@/api'

const list = ref([])
const keyword = ref('')
const dialogVisible = ref(false)
const form = ref({ id: null, name: '', employeeNo: '', department: '', phone: '', homeAddress: '', homeLat: 0, homeLng: 0 })

const filtered = computed(() => {
  if (!keyword.value) return list.value
  const k = keyword.value.toLowerCase()
  return list.value.filter(e =>
    e.name?.toLowerCase().includes(k) ||
    e.employeeNo?.toLowerCase().includes(k) ||
    e.department?.toLowerCase().includes(k)
  )
})

async function load() {
  const res = await api.get('/employees')
  list.value = res.data
}
function showDialog(row) {
  form.value = row ? { ...row } : { id: null, name: '', employeeNo: '', department: '', phone: '', homeAddress: '', homeLat: 0, homeLng: 0 }
  dialogVisible.value = true
}
async function save() {
  if (form.value.id) await api.put(`/employees/${form.value.id}`, form.value)
  else await api.post('/employees', form.value)
  dialogVisible.value = false
  ElMessage.success('保存成功')
  load()
}
async function remove(row) {
  await ElMessageBox.confirm('确定删除此员工？', '提示', { type: 'warning' })
  await api.delete(`/employees/${row.id}`)
  ElMessage.success('已删除')
  load()
}
onMounted(load)
</script>
