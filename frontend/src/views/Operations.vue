<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">运营管理</h2>
      <el-button type="primary" @click="extraShiftDialog = true">
        <el-icon><Plus /></el-icon> 新增临时加班车
      </el-button>
    </div>

    <el-row :gutter="16">
      <el-col :span="12">
        <el-card shadow="never">
          <template #header>
            <b>候补名单</b>
            <el-tag type="warning" style="margin-left:10px">{{ waitList.length }} 人</el-tag>
          </template>
          <el-table :data="waitList" size="small" empty-text="暂无候补人员">
            <el-table-column label="员工" width="160">
              <template #default="{row}">
                <div style="display:flex; align-items:center; gap:8px">
                  <el-avatar :size="28" style="background:#E6A23C">{{ row.employee?.name?.[0] }}</el-avatar>
                  <div>
                    <div>{{ row.employee?.name }}</div>
                    <div style="font-size:11px; color:#909399">{{ row.employee?.department }}</div>
                  </div>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="班次" prop="shiftId" width="80" align="center" />
            <el-table-column label="候补序号" prop="seq" width="100" align="center">
              <template #default="{row}">
                <el-tag v-if="row.seq === 1" type="danger">第 {{ row.seq }} 位</el-tag>
                <el-tag v-else size="small">第 {{ row.seq }} 位</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{row}">
                <el-tag :type="row.status === 'waiting' ? 'warning' : 'success'" size="small">
                  {{ row.status === 'waiting' ? '候补中' : '已安排' }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card shadow="never">
          <template #header>
            <b>临时加班车</b>
          </template>
          <el-table :data="extraShifts" size="small" empty-text="暂无加班车">
            <el-table-column prop="name" label="班次名称" />
            <el-table-column prop="departureTime" label="发车时间" width="100" />
            <el-table-column label="座位/已坐" width="100" align="center">
              <template #default="{row}">
                {{ row.assignments?.length || 0 }}/{{ row.vehicle?.totalSeats || 0 }}
              </template>
            </el-table-column>
            <el-table-column label="满载率" width="130">
              <template #default="{row}">
                <el-progress
                  :percentage="Math.round(((row.assignments?.length || 0) / (row.vehicle?.totalSeats || 1)) * 100)"
                  :stroke-width="8" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="80" align="center">
              <template #default="{row}">
                <el-button size="small" link type="danger" @click="removeExtraShift(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="24">
        <el-card shadow="never">
          <template #header>
            <b>今日退订记录</b>
          </template>
          <el-alert type="info" show-icon :closable="false" style="margin-bottom:12px">
            员工退订后，座位会自动释放并按候补顺序安排下一位候补人员自动补位
          </el-alert>
          <el-table :data="cancelledList" size="small" empty-text="暂无退订">
            <el-table-column label="员工">
              <template #default="{row}">
                <span v-if="row.employee">{{ row.employee.name }} ({{ row.employee.employeeNo }})</span>
                <span v-else>-</span>
              </template>
            </el-table-column>
            <el-table-column label="座位号" prop="seatLabel" width="100" />
            <el-table-column label="状态">
              <template #default="{row}">
                <el-tag type="info" size="small">{{ row.status === 'cancelled' ? '已退订' : row.status }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="extraShiftDialog" title="新增临时加班车" width="500px">
      <el-form :model="extraForm" label-width="100px">
        <el-form-item label="线路">
          <el-select v-model="extraForm.routeId" style="width:100%">
            <el-option v-for="r in routes" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="车辆">
          <el-select v-model="extraForm.vehicleId" style="width:100%">
            <el-option v-for="v in vehicles" :key="v.id" :label="`${v.plateNo} (${v.model}, ${v.totalSeats}座)`" :value="v.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期"><el-date-picker v-model="extraForm.date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
        <el-form-item label="发车时间"><el-time-picker v-model="extraForm.departureTime" format="HH:mm" value-format="HH:mm" style="width:100%" /></el-form-item>
        <el-form-item label="班次名称"><el-input v-model="extraForm.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="extraShiftDialog=false">取消</el-button>
        <el-button type="primary" @click="addExtraShift">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import api from '@/api'

const date = ref('2026-06-22')
const waitList = ref([])
const extraShifts = ref([])
const cancelledList = ref([])
const routes = ref([])
const vehicles = ref([])
const extraShiftDialog = ref(false)
const extraForm = ref({
  routeId: null, vehicleId: null, date: '2026-06-22', departureTime: '08:00', name: ''
})

async function load() {
  const [wRes, sRes, rRes, vRes, aRes] = await Promise.all([
    api.get('/waitlist'),
    api.get('/shifts', { params: { date: date.value } }),
    api.get('/routes'),
    api.get('/vehicles'),
    api.get('/assignments')
  ])
  waitList.value = wRes.data.filter(w => w.status === 'waiting')
  extraShifts.value = sRes.data.filter(s => s.isExtra)
  routes.value = rRes.data
  vehicles.value = vRes.data
  cancelledList.value = aRes.data.filter(a => a.status === 'cancelled')
}

async function addExtraShift() {
  await api.post('/extrashifts', extraForm.value)
  extraShiftDialog.value = false
  ElMessage.success('加班车已添加')
  load()
}

async function removeExtraShift(row) {
  await ElMessageBox.confirm('确定删除此加班车班次？', '提示', { type: 'warning' })
  await api.delete(`/shifts/${row.id}`)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>
