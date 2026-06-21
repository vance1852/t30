<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">车辆管理</h2>
      <el-button type="primary" @click="showDialog()">新增车辆</el-button>
    </div>
    <el-card shadow="never">
      <el-table :data="list" size="default">
        <el-table-column prop="plateNo" label="车牌号" width="120" />
        <el-table-column prop="model" label="车型" width="180" />
        <el-table-column label="座位布局">
          <template #default="{ row }">
            {{ row.seatRows }} 排 × {{ row.seatCols }} 列
          </template>
        </el-table-column>
        <el-table-column prop="totalSeats" label="总座位数" width="120" align="center" />
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="showDialog(row)">编辑</el-button>
            <el-button size="small" link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑车辆' : '新增车辆'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="车牌号"><el-input v-model="form.plateNo" /></el-form-item>
        <el-form-item label="车型"><el-input v-model="form.model" /></el-form-item>
        <el-form-item label="座位排数"><el-input-number v-model="form.seatRows" :min="1" /></el-form-item>
        <el-form-item label="座位列数"><el-input-number v-model="form.seatCols" :min="1" /></el-form-item>
        <el-form-item label="总座位数"><el-input-number v-model="form.totalSeats" :min="1" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible=false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const list = ref([])
const dialogVisible = ref(false)
const form = ref({ id: null, plateNo: '', model: '', seatRows: 10, seatCols: 4, totalSeats: 40 })

async function load() {
  const res = await api.get('/vehicles')
  list.value = res.data
}
function showDialog(row) {
  form.value = row ? { ...row } : { id: null, plateNo: '', model: '', seatRows: 10, seatCols: 4, totalSeats: 40 }
  dialogVisible.value = true
}
async function save() {
  if (form.value.id) await api.put(`/vehicles/${form.value.id}`, form.value)
  else await api.post('/vehicles', form.value)
  dialogVisible.value = false
  ElMessage.success('保存成功')
  load()
}
async function remove(row) {
  await ElMessageBox.confirm('确定删除此车辆？', '提示', { type: 'warning' })
  await api.delete(`/vehicles/${row.id}`)
  ElMessage.success('已删除')
  load()
}
onMounted(load)
</script>
