<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">线路与班次管理</h2>
      <div>
        <el-button type="primary" @click="showRouteDialog()">新增线路</el-button>
      </div>
    </div>

    <el-row :gutter="16">
      <el-col :span="8">
        <el-card shadow="never">
          <template #header><b>线路列表</b></template>
          <el-scrollbar style="max-height:600px">
            <div
              v-for="r in routes"
              :key="r.id"
              class="route-item"
              :class="{active: selectedRouteId === r.id}"
              @click="selectRoute(r)">
              <div class="route-name">
                <span class="dot" :style="{background: r.color}"></span>
                {{ r.name }}
              </div>
              <div class="route-desc">{{ r.description }}</div>
              <div class="route-meta">
                <el-tag size="small" :type="r.direction === 'morning' ? 'success' : 'warning'">
                  {{ r.direction === 'morning' ? '早班' : '晚班' }}
                </el-tag>
                <span>{{ r.stops?.length || 0 }} 站点</span>
              </div>
            </div>
          </el-scrollbar>
        </el-card>
      </el-col>
      <el-col :span="16">
        <el-card v-if="selectedRoute" shadow="never">
          <template #header>
            <div style="display:flex; justify-content:space-between; align-items:center">
              <b>{{ selectedRoute.name }} - 站点与班次</b>
              <div>
                <el-button size="small" @click="showStopDialog()">新增站点</el-button>
                <el-button size="small" type="primary" @click="showShiftDialog()">新增班次</el-button>
              </div>
            </div>
          </template>
          <el-tabs v-model="activeTab">
            <el-tab-pane label="站点线路图" name="stops">
              <div class="stop-list">
                <div v-for="(s, i) in sortedStops" :key="s.id" class="route-stop-line">
                  <div class="stop-line" v-if="i < sortedStops.length - 1"></div>
                  <div class="stop-dot" :class="s.type"></div>
                  <div class="stop-info">
                    <div class="stop-name">{{ s.seq }}. {{ s.name }}</div>
                    <div class="stop-meta">
                      <el-tag size="small" :type="stopTypeTag(s.type)">{{ stopTypeText(s.type) }}</el-tag>
                      <span>{{ s.arriveTime }}</span>
                      <span>里程 {{ s.mileage }} km</span>
                      <el-button size="small" link type="danger" @click="deleteStop(s.id)">删除</el-button>
                    </div>
                  </div>
                </div>
              </div>
            </el-tab-pane>
            <el-tab-pane label="班次列表" name="shifts">
              <el-table :data="shifts" size="small">
                <el-table-column prop="name" label="班次名称" />
                <el-table-column prop="shiftType" label="类型" width="80">
                  <template #default="{row}">
                    <el-tag size="small" :type="row.isExtra ? 'warning' : (row.shiftType === 'morning' ? 'success' : '')">
                      {{ row.isExtra ? '加班' : (row.shiftType === 'morning' ? '早' : '晚') }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="departureTime" label="发车时间" width="100" />
                <el-table-column prop="vehicle.model" label="车型" />
                <el-table-column label="座位/已坐" width="120">
                  <template #default="{row}">
                    {{ row.assignments?.length || 0 }} / {{ row.vehicle?.totalSeats || 0 }}
                  </template>
                </el-table-column>
                <el-table-column label="满载率" width="140">
                  <template #default="{row}">
                    <el-progress
                      :percentage="Math.round(((row.assignments?.length || 0) / (row.vehicle?.totalSeats || 1)) * 100)"
                      :stroke-width="10" />
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="160">
                  <template #default="{row}">
                    <el-button size="small" link type="primary" @click="$router.push({path:'/scheduling', query:{shiftId:row.id}})">排班</el-button>
                    <el-button size="small" link type="danger" @click="deleteShift(row.id)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-tab-pane>
          </el-tabs>
        </el-card>
        <el-empty v-else description="请选择左侧线路查看详情" />
      </el-col>
    </el-row>

    <el-dialog v-model="routeDialogVisible" :title="routeForm.id ? '编辑线路' : '新增线路'" width="500px">
      <el-form :model="routeForm" label-width="80px">
        <el-form-item label="线路名称"><el-input v-model="routeForm.name" /></el-form-item>
        <el-form-item label="方向">
          <el-select v-model="routeForm.direction" style="width:100%">
            <el-option label="早班（进城）" value="morning" />
            <el-option label="晚班（返程）" value="evening" />
          </el-select>
        </el-form-item>
        <el-form-item label="线路颜色">
          <el-color-picker v-model="routeForm.color" />
        </el-form-item>
        <el-form-item label="描述"><el-input v-model="routeForm.description" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="routeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveRoute">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="stopDialogVisible" title="新增站点" width="500px">
      <el-form :model="stopForm" label-width="100px">
        <el-form-item label="站点名称"><el-input v-model="stopForm.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="stopForm.type" style="width:100%">
            <el-option label="上车点" value="pickup" />
            <el-option label="下车点" value="dropoff" />
            <el-option label="上下车点" value="both" />
          </el-select>
        </el-form-item>
        <el-form-item label="顺序"><el-input-number v-model="stopForm.seq" :min="1" /></el-form-item>
        <el-form-item label="到达时间"><el-time-picker v-model="stopForm.arriveTime" format="HH:mm" value-format="HH:mm" style="width:100%" /></el-form-item>
        <el-form-item label="里程(km)"><el-input-number v-model="stopForm.mileage" :min="0" :precision="1" /></el-form-item>
        <el-form-item label="纬度"><el-input-number v-model="stopForm.latitude" :precision="6" /></el-form-item>
        <el-form-item label="经度"><el-input-number v-model="stopForm.longitude" :precision="6" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stopDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveStop">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="shiftDialogVisible" title="新增班次" width="500px">
      <el-form :model="shiftForm" label-width="100px">
        <el-form-item label="班次名称"><el-input v-model="shiftForm.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="shiftForm.shiftType" style="width:100%">
            <el-option label="早班" value="morning" />
            <el-option label="晚班" value="evening" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期"><el-date-picker v-model="shiftForm.date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
        <el-form-item label="发车时间"><el-time-picker v-model="shiftForm.departureTime" format="HH:mm" value-format="HH:mm" style="width:100%" /></el-form-item>
        <el-form-item label="车辆">
          <el-select v-model="shiftForm.vehicleId" style="width:100%">
            <el-option v-for="v in vehicles" :key="v.id" :label="`${v.plateNo} (${v.model}, ${v.totalSeats}座)`" :value="v.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="shiftDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveShift">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const routes = ref([])
const selectedRouteId = ref(null)
const activeTab = ref('stops')
const vehicles = ref([])
const shifts = ref([])

const routeDialogVisible = ref(false)
const stopDialogVisible = ref(false)
const shiftDialogVisible = ref(false)

const routeForm = ref({ id: null, name: '', direction: 'morning', color: '#409EFF', description: '' })
const stopForm = ref({ name: '', type: 'pickup', seq: 1, arriveTime: '07:00', mileage: 0, latitude: 0, longitude: 0 })
const shiftForm = ref({ name: '', shiftType: 'morning', date: '2026-06-22', departureTime: '07:00', vehicleId: null })

const selectedRoute = computed(() => routes.value.find(r => r.id === selectedRouteId.value))
const sortedStops = computed(() => (selectedRoute.value?.stops || []).slice().sort((a, b) => a.seq - b.seq))

function stopTypeText(t) { return t === 'pickup' ? '上车点' : t === 'dropoff' ? '下车点' : '上下车点' }
function stopTypeTag(t) { return t === 'pickup' ? 'success' : t === 'dropoff' ? 'danger' : 'warning' }

async function loadRoutes() {
  const res = await api.get('/routes')
  routes.value = res.data
  if (routes.value.length > 0 && !selectedRouteId.value) {
    selectRoute(routes.value[0])
  }
}
async function loadVehicles() {
  const res = await api.get('/vehicles')
  vehicles.value = res.data
}
async function selectRoute(r) {
  selectedRouteId.value = r.id
  const res = await api.get(`/routes/${r.id}`)
  const idx = routes.value.findIndex(x => x.id === r.id)
  if (idx >= 0) routes.value[idx] = res.data
  const sRes = await api.get('/shifts', { params: { routeId: r.id, date: '2026-06-22' } })
  shifts.value = sRes.data
}
function showRouteDialog() {
  routeForm.value = { id: null, name: '', direction: 'morning', color: '#409EFF', description: '' }
  routeDialogVisible.value = true
}
async function saveRoute() {
  if (routeForm.value.id) {
    await api.put(`/routes/${routeForm.value.id}`, routeForm.value)
  } else {
    await api.post('/routes', routeForm.value)
  }
  routeDialogVisible.value = false
  ElMessage.success('保存成功')
  loadRoutes()
}
function showStopDialog() {
  stopForm.value = { name: '', type: 'pickup', seq: (sortedStops.value.length || 0) + 1, arriveTime: '07:00', mileage: 0, latitude: 0, longitude: 0 }
  stopDialogVisible.value = true
}
async function saveStop() {
  stopForm.value.routeId = selectedRouteId.value
  await api.post('/stops', stopForm.value)
  stopDialogVisible.value = false
  ElMessage.success('保存成功')
  selectRoute(selectedRoute.value)
}
async function deleteStop(id) {
  await ElMessageBox.confirm('确定删除此站点？', '提示', { type: 'warning' })
  await api.delete(`/stops/${id}`)
  ElMessage.success('已删除')
  selectRoute(selectedRoute.value)
}
function showShiftDialog() {
  shiftForm.value = { name: '', shiftType: selectedRoute.value?.direction || 'morning', date: '2026-06-22', departureTime: '07:00', vehicleId: vehicles.value[0]?.id }
  shiftDialogVisible.value = true
}
async function saveShift() {
  shiftForm.value.routeId = selectedRouteId.value
  shiftForm.value.vehicleID = shiftForm.value.vehicleId
  await api.post('/shifts', shiftForm.value)
  shiftDialogVisible.value = false
  ElMessage.success('保存成功')
  selectRoute(selectedRoute.value)
}
async function deleteShift(id) {
  await ElMessageBox.confirm('确定删除此班次？', '提示', { type: 'warning' })
  await api.delete(`/shifts/${id}`)
  ElMessage.success('已删除')
  selectRoute(selectedRoute.value)
}

onMounted(() => {
  loadRoutes()
  loadVehicles()
})
</script>

<style scoped>
.route-item {
  padding: 14px;
  border-radius: 6px;
  cursor: pointer;
  margin-bottom: 8px;
  border: 1px solid #e4e7ed;
  transition: all 0.2s;
}
.route-item:hover { background: #ecf5ff; }
.route-item.active { background: #ecf5ff; border-color: #409EFF; }
.route-name { display: flex; align-items: center; gap: 8px; font-weight: 500; color: #303133; margin-bottom: 4px; }
.dot { width: 10px; height: 10px; border-radius: 50%; }
.route-desc { font-size: 12px; color: #909399; margin-bottom: 6px; }
.route-meta { display: flex; gap: 8px; align-items: center; font-size: 12px; color: #606266; }
.stop-list { padding: 16px 0; }
</style>
