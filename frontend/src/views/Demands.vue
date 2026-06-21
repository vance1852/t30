<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">员工通勤需求</h2>
      <div style="display:flex; gap:10px">
        <el-select v-model="filterShiftType" placeholder="班次类型" clearable style="width:120px">
          <el-option label="早班" value="morning" />
          <el-option label="晚班" value="evening" />
        </el-select>
        <el-select v-model="filterStatus" placeholder="状态" clearable style="width:120px">
          <el-option label="有效" value="active" />
          <el-option label="已停用" value="inactive" />
        </el-select>
        <el-button type="primary" @click="showDialog()">新增需求</el-button>
      </div>
    </div>
    <el-card shadow="never">
      <el-table :data="filtered" size="default">
        <el-table-column label="员工" width="180">
          <template #default="{row}">
            <div style="display:flex; align-items:center; gap:8px">
              <el-avatar :size="28" style="background:#67C23A">{{ row.employee?.name?.[0] }}</el-avatar>
              <div>
                <div>{{ row.employee?.name }}</div>
                <div style="font-size:11px; color:#909399">{{ row.employee?.department }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="班次类型" width="100">
          <template #default="{row}">
            <el-tag :type="row.shiftType === 'morning' ? 'success' : 'warning'" size="small">
              {{ row.shiftType === 'morning' ? '早班' : '晚班' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="偏好上车点" min-width="140">
          <template #default="{row}">{{ getStopName(row.preferredPickup) }}</template>
        </el-table-column>
        <el-table-column label="偏好下车点" min-width="140">
          <template #default="{row}">{{ getStopName(row.preferredDropoff) }}</template>
        </el-table-column>
        <el-table-column label="座位偏好" width="100">
          <template #default="{row}">{{ seatPrefText(row.seatPreference) }}</template>
        </el-table-column>
        <el-table-column label="有效期">
          <template #default="{row}">{{ row.effectiveStart }} 至 {{ row.effectiveEnd }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{row}">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '有效' : '停用' }}
            </el-tag>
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

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑需求' : '新增需求'" width="600px">
      <el-form :model="form" label-width="110px">
        <el-row :gutter="16">
          <el-col :span="24">
            <el-form-item label="员工">
              <el-select v-model="form.employeeId" style="width:100%" filterable placeholder="选择员工">
                <el-option v-for="e in employees" :key="e.id" :label="`${e.name} (${e.employeeNo})`" :value="e.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="班次类型">
              <el-select v-model="form.shiftType" style="width:100%">
                <el-option label="早班" value="morning" />
                <el-option label="晚班" value="evening" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="座位偏好">
              <el-select v-model="form.seatPreference" style="width:100%">
                <el-option label="靠窗" value="window" />
                <el-option label="靠过道" value="aisle" />
                <el-option label="无偏好" value="any" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="上车点">
              <el-select v-model="form.preferredPickup" style="width:100%" filterable>
                <el-option v-for="s in pickupStops" :key="s.id" :label="s.name" :value="s.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="下车点">
              <el-select v-model="form.preferredDropoff" style="width:100%" filterable>
                <el-option v-for="s in dropoffStops" :key="s.id" :label="s.name" :value="s.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="生效日期">
              <el-date-picker v-model="form.effectiveStart" type="date" value-format="YYYY-MM-DD" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="失效日期">
              <el-date-picker v-model="form.effectiveEnd" type="date" value-format="YYYY-MM-DD" style="width:100%" />
            </el-form-item>
          </el-col>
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
import api from '@/api'

const list = ref([])
const employees = ref([])
const stops = ref([])
const filterShiftType = ref('')
const filterStatus = ref('')
const dialogVisible = ref(false)
const form = ref({
  id: null, employeeId: null, shiftType: 'morning', seatPreference: 'any',
  preferredPickup: null, preferredDropoff: null,
  effectiveStart: '2026-06-01', effectiveEnd: '2026-12-31'
})

const filtered = computed(() => list.value.filter(d =>
  (!filterShiftType.value || d.shiftType === filterShiftType.value) &&
  (!filterStatus.value || d.status === filterStatus.value)
))

const pickupStops = computed(() => stops.value.filter(s => s.type === 'pickup' || s.type === 'both'))
const dropoffStops = computed(() => stops.value.filter(s => s.type === 'dropoff' || s.type === 'both'))

function seatPrefText(p) {
  return p === 'window' ? '靠窗' : p === 'aisle' ? '靠过道' : '无偏好'
}
function getStopName(id) {
  return stops.value.find(s => s.id === id)?.name || '-'
}

async function load() {
  const [dRes, eRes, sRes] = await Promise.all([
    api.get('/demands'), api.get('/employees'), api.get('/stops')
  ])
  list.value = dRes.data
  employees.value = eRes.data
  stops.value = sRes.data
}

function showDialog(row) {
  if (row) {
    form.value = { ...row, employeeId: row.employeeId }
  } else {
    form.value = {
      id: null, employeeId: null, shiftType: 'morning', seatPreference: 'any',
      preferredPickup: null, preferredDropoff: null,
      effectiveStart: '2026-06-01', effectiveEnd: '2026-12-31'
    }
  }
  dialogVisible.value = true
}

async function save() {
  const payload = { ...form.value, status: 'active' }
  if (payload.id) await api.put(`/demands/${payload.id}`, payload)
  else await api.post('/demands', payload)
  dialogVisible.value = false
  ElMessage.success('保存成功')
  load()
}

async function remove(row) {
  await ElMessageBox.confirm('确定删除此需求？', '提示', { type: 'warning' })
  await api.delete(`/demands/${row.id}`)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>
