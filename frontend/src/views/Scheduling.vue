<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">智能排班与排座</h2>
      <div style="display:flex; gap:10px; align-items:center">
        <el-date-picker v-model="date" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" />
        <el-select v-model="shiftTypeFilter" placeholder="班次类型" clearable style="width:120px">
          <el-option label="早班" value="morning" />
          <el-option label="晚班" value="evening" />
        </el-select>
        <el-button type="primary" @click="runScheduling('optimized')" :loading="scheduling">
          <el-icon><MagicStick /></el-icon> 优化排班
        </el-button>
        <el-button @click="runScheduling('baseline')" :loading="scheduling">
          <el-icon><Sort /></el-icon> 基线对比
        </el-button>
      </div>
    </div>

    <el-row :gutter="16" v-if="scheduleResult">
      <el-col :span="6"><div class="stat-card"><div class="label">已分配人数</div><div class="value success">{{ scheduleResult.totalAssigned }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">未分配</div><div class="value warning">{{ scheduleResult.totalUnassigned }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">候补人数</div><div class="value danger">{{ scheduleResult.totalWaitList }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">平均满载率</div><div class="value primary">{{ pct(scheduleResult.avgLoadRate) }}%</div></div></el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="10">
        <el-card shadow="never">
          <template #header>
            <b>班次列表（可拖拽员工换班）</b>
          </template>
          <el-collapse v-model="activeShift">
            <el-collapse-item
              v-for="s in shiftsFiltered"
              :key="s.id"
              :name="String(s.id)">
              <template #title>
                <div class="shift-title-bar">
                  <span class="shift-title-left">
                    <el-tag size="small" :type="s.isExtra ? 'warning' : ''" style="margin-right:8px">{{ s.isExtra ? '加班' : (s.shiftType === 'morning' ? '早' : '晚') }}</el-tag>
                    <b>{{ s.name }}</b> - {{ s.departureTime }}
                  </span>
                  <span class="shift-title-right">
                    <span class="seat-count">{{ s.assignments?.length || 0 }} / {{ s.vehicle?.totalSeats || 0 }}</span>
                    <el-progress :percentage="loadRatePct(s)" :stroke-width="8" class="shift-progress" />
                  </span>
                </div>
              </template>
              <div
                class="shift-employees drop-target"
                :class="{'drag-over': dragOverShiftId === s.id, 'drag-shake': dragOverShiftId === s.id && !canDrop(s.id)}"
                @dragover.prevent="onDragOver(s.id, $event)"
                @dragleave="onDragLeave(s.id)"
                @drop="handleDrop(s.id)">
                <div
                  v-for="a in s.assignments"
                  :key="a.id"
                  class="employee-chip"
                  :class="{'dragging': draggingAssignment?.id === a.id}"
                  draggable="true"
                  @dragstart="startDrag(a, $event)"
                  @dragend="endDrag()">
                  <el-avatar :size="28" style="background:#409EFF">{{ a.employee?.name?.[0] || '?' }}</el-avatar>
                  <div style="flex:1">
                    <div class="emp-name">{{ a.employee?.name }}</div>
                    <div class="emp-seat">{{ a.seatLabel }} · {{ a.employee?.department }}</div>
                  </div>
                  <el-dropdown trigger="click">
                    <el-icon style="cursor:pointer"><MoreFilled /></el-icon>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item @click="cancelAssignment(a.id)">退订</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
                <div v-if="!s.assignments?.length" class="shift-empty">
                  <el-empty description="此班次暂无人员" :image-size="60" />
                </div>
              </div>
            </el-collapse-item>
          </el-collapse>
        </el-card>
      </el-col>

      <el-col :span="14">
        <el-card shadow="never" v-if="currentShift">
          <template #header>
            <div style="display:flex; justify-content:space-between; align-items:center">
              <b>{{ currentShift.name }} - 座位分布图</b>
              <span>
                <el-tag type="info">车型: {{ currentShift.vehicle?.model }}</el-tag>
                <el-tag type="success" style="margin-left:8px">{{ currentShift.assignments?.length || 0 }} / {{ currentShift.vehicle?.totalSeats || 0 }} 座</el-tag>
              </span>
            </div>
          </template>
          <div class="bus-layout">
            <div class="seat-grid">
              <div v-for="row in rows" :key="row" class="seat-row">
                <span class="row-label">{{ row }}</span>
                <template v-for="col in cols" :key="col">
                  <div
                    class="seat"
                    :class="seatClass(row-1, col-1)"
                    @click="selectSeat(row-1, col-1)"
                    @mouseenter="hoverSeat = {row: row-1, col: col-1}"
                    @mouseleave="hoverSeat = null">
                    {{ seatLabel(row-1, col-1) }}
                  </div>
                  <div class="seat-aisle" v-if="col === Math.ceil(cols/2)"></div>
                </template>
              </div>
              <div class="legend">
                <div class="legend-item"><div class="legend-box" style="background:#fff; border:1px solid #dcdfe6"></div>空座</div>
                <div class="legend-item"><div class="legend-box" style="background:#409EFF"></div>已占</div>
                <div class="legend-item"><div class="legend-box" style="background:linear-gradient(135deg,#409EFF,#79bbff)"></div>靠窗</div>
                <div class="legend-item"><div class="legend-box" style="background:#67C23A"></div>当前选中</div>
              </div>
            </div>
            <div class="bus-info">
              <el-divider content-position="left">线路站点</el-divider>
              <div v-for="(stop, i) in routeStops" :key="stop.id" class="route-stop-line">
                <div class="stop-line" v-if="i < routeStops.length - 1"></div>
                <div class="stop-dot" :class="stop.type"></div>
                <div class="stop-info">
                  <div class="stop-name">{{ stop.seq }}. {{ stop.name }}</div>
                  <div class="stop-meta">{{ stop.arriveTime }} · {{ stop.mileage }}km</div>
                </div>
              </div>
              <el-divider content-position="left" v-if="selectedAssignment">座位信息</el-divider>
              <div v-if="selectedAssignment" class="assignment-detail">
                <div style="display:flex; align-items:center; gap:12px; margin-bottom:12px">
                  <el-avatar :size="48" style="background:#409EFF">
                    {{ selectedAssignment.employee?.name?.[0] }}
                  </el-avatar>
                  <div>
                    <div style="font-size:16px; font-weight:600">{{ selectedAssignment.employee?.name }}</div>
                    <div style="font-size:12px; color:#909399">{{ selectedAssignment.employee?.employeeNo }} · {{ selectedAssignment.employee?.department }}</div>
                  </div>
                </div>
                <el-descriptions :column="1" size="small" border>
                  <el-descriptions-item label="座位号">{{ selectedAssignment.seatLabel }}</el-descriptions-item>
                  <el-descriptions-item label="偏好座位">{{ seatPrefText(selectedAssignment.demand?.seatPreference) }}</el-descriptions-item>
                  <el-descriptions-item label="上车点">{{ getStopName(selectedAssignment.pickupStopId) }}</el-descriptions-item>
                  <el-descriptions-item label="下车点">{{ getStopName(selectedAssignment.dropoffStopId) }}</el-descriptions-item>
                  <el-descriptions-item label="状态">
                    <el-tag :type="selectedAssignment.status === 'confirmed' ? 'success' : 'info'">
                      {{ selectedAssignment.status === 'confirmed' ? '已确认' : selectedAssignment.status }}
                    </el-tag>
                  </el-descriptions-item>
                </el-descriptions>
              </div>
              <div v-else style="color:#909399; font-size:13px; margin-top:20px">
                点击座位查看乘客详情，或拖拽左侧员工卡片到其他班次进行调班
              </div>
            </div>
          </div>
        </el-card>
        <el-empty v-else description="请选择左侧班次查看座位分布" />
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { MagicStick, Sort, MoreFilled } from '@element-plus/icons-vue'
import api from '@/api'

const date = ref('2026-06-22')
const shiftTypeFilter = ref('')
const shifts = ref([])
const activeShift = ref([])
const scheduleResult = ref(null)
const scheduling = ref(false)
const selectedAssignment = ref(null)
const hoverSeat = ref(null)
const draggingAssignment = ref(null)
const dragOverShiftId = ref(null)
const moveLoading = ref(false)

const shiftsFiltered = computed(() => {
  if (!shiftTypeFilter.value) return shifts.value
  return shifts.value.filter(s => s.shiftType === shiftTypeFilter.value)
})

const currentShift = computed(() => {
  const id = activeShift.value?.[0]
  return shifts.value.find(s => String(s.id) === id)
})

const rows = computed(() => currentShift.value?.vehicle?.seatRows || 0)
const cols = computed(() => currentShift.value?.vehicle?.seatCols || 0)

const routeStops = computed(() => {
  const r = currentShift.value?.route
  if (!r?.stops) return []
  return [...r.stops].sort((a, b) => a.seq - b.seq)
})

function pct(v) { return Math.round((v || 0) * 100) }
function loadRatePct(s) {
  return Math.round(((s.assignments?.length || 0) / (s.vehicle?.totalSeats || 1)) * 100)
}
function seatPrefText(p) {
  return p === 'window' ? '靠窗' : p === 'aisle' ? '靠过道' : '无偏好'
}
function seatLabel(r, c) {
  return `${r+1}${String.fromCharCode(65+c)}`
}
function getAssignmentAt(r, c) {
  return currentShift.value?.assignments?.find(a => a.seatRow === r && a.seatCol === c)
}
function isWindow(r, c) {
  return c === 0 || c === cols.value - 1
}
function seatClass(r, c) {
  const a = getAssignmentAt(r, c)
  const sel = selectedAssignment.value
  const isSel = sel && sel.seatRow === r && sel.seatCol === c && sel.shiftId === currentShift.value?.id
  return {
    available: !a,
    occupied: !!a,
    window: isWindow(r, c) && !!a,
    selected: isSel,
  }
}
function selectSeat(r, c) {
  selectedAssignment.value = getAssignmentAt(r, c)
}
function getStopName(id) {
  return routeStops.value.find(s => s.id === id)?.name || '-'
}

async function loadShifts() {
  const res = await api.get('/shifts', { params: { date: date.value } })
  shifts.value = res.data
  if (res.data.length > 0 && (!activeShift.value || activeShift.value.length === 0)) {
    activeShift.value = [String(res.data[0].id)]
  }
  await loadCurrentShiftDetail()
  await loadResult()
}

async function loadCurrentShiftDetail() {
  if (!activeShift.value?.[0]) return
  const res = await api.get(`/shifts/${activeShift.value[0]}`)
  const idx = shifts.value.findIndex(s => String(s.id) === activeShift.value[0])
  if (idx >= 0) shifts.value[idx] = res.data
}

async function loadResult() {
  try {
    const res = await api.get('/scheduling/result', { params: { date: date.value } })
    scheduleResult.value = res.data
  } catch(e) {}
}

async function runScheduling(mode) {
  scheduling.value = true
  try {
    await ElMessageBox.confirm(
      mode === 'optimized' ? '将运行优化算法进行排班，会清除当前排班结果，确定继续？' : '将运行先到先得基线算法，用于效果对比，确定继续？',
      '提示',
      { type: 'warning' }
    )
    const res = await api.post('/scheduling/run', null, { params: { date: date.value, mode } })
    scheduleResult.value = res.data
    ElMessage.success(mode === 'optimized' ? `优化排班完成：已分配${res.data.totalAssigned}人，平均满载率${pct(res.data.avgLoadRate)}%` : `基线排班完成：已分配${res.data.totalAssigned}人，平均满载率${pct(res.data.avgLoadRate)}%`)
    await loadShifts()
  } catch(e) {}
  finally { scheduling.value = false }
}

function startDrag(a, e) {
  draggingAssignment.value = a
  dragOverShiftId.value = null
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(a.id))
  }
}
function endDrag() {
  draggingAssignment.value = null
  dragOverShiftId.value = null
}
function canDrop(shiftId) {
  if (!draggingAssignment.value) return false
  if (draggingAssignment.value.shiftId === shiftId) return false
  const target = shifts.value.find(s => s.id === shiftId)
  if (!target) return false
  const cap = target.vehicle?.totalSeats || 0
  const cur = target.assignments?.length || 0
  if (cur >= cap) return false
  return true
}
function onDragOver(shiftId, e) {
  dragOverShiftId.value = shiftId
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = canDrop(shiftId) ? 'move' : 'none'
  }
}
function onDragLeave(shiftId) {
  if (dragOverShiftId.value === shiftId) {
    dragOverShiftId.value = null
  }
}

async function handleDrop(targetShiftId) {
  if (!draggingAssignment.value) return
  const fromId = draggingAssignment.value.shiftId
  if (fromId === targetShiftId) {
    endDrag()
    return
  }
  if (!canDrop(targetShiftId)) {
    ElMessage.error('目标班次已满员或无法调入')
    endDrag()
    return
  }
  if (moveLoading.value) return
  moveLoading.value = true
  try {
    const empName = draggingAssignment.value.employee?.name || '员工'
    await api.post('/assignments/move', {
      assignmentId: draggingAssignment.value.id,
      toShiftId: targetShiftId
    })
    const target = shifts.value.find(s => s.id === targetShiftId)
    ElMessage.success(`${empName} 已成功调班到 ${target?.name || '目标班次'}`)
    await loadShifts()
  } catch(e) {
    const msg = e?.response?.data?.error || '调班失败，请重试'
    ElMessage.error(msg)
  } finally {
    moveLoading.value = false
    endDrag()
  }
}

async function cancelAssignment(id) {
  await ElMessageBox.confirm('确定要取消该员工的座位？候补人员将自动补上', '提示', { type: 'warning' })
  try {
    const res = await api.post(`/assignments/${id}/cancel`)
    if (res.data?.autoAssigned?.employee?.name) {
      ElMessage.success(`已退订，候补人员 ${res.data.autoAssigned.employee.name} 已自动补位`)
    } else {
      ElMessage.success('已退订')
    }
    await loadShifts()
  } catch(e) {
    ElMessage.error(e?.response?.data?.error || '退订失败')
  }
}

watch(activeShift, loadCurrentShiftDetail)
watch(date, loadShifts)

onMounted(loadShifts)
</script>

<style scoped>
.shift-title-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  padding-right: 20px;
  min-height: 32px;
}
.shift-title-left {
  display: flex;
  align-items: center;
  flex: 1;
}
.shift-title-right {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 200px;
  justify-content: flex-end;
}
.seat-count {
  font-size: 12px;
  color: #606266;
  font-weight: normal;
  white-space: nowrap;
}
.shift-progress {
  width: 140px;
  display: flex;
  align-items: center;
}
:deep(.shift-progress .el-progress) {
  display: flex;
  align-items: center;
}

.shift-employees {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding: 12px;
  min-height: 80px;
  border-radius: 6px;
  transition: all 0.2s;
  align-items: flex-start;
  align-content: flex-start;
}
.shift-empty {
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 60px;
}
.employee-chip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 6px;
  cursor: move;
  border: 1px solid #e4e7ed;
  transition: all 0.2s;
  user-select: none;
}
.employee-chip:hover {
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  border-color: #409EFF;
}
.employee-chip.dragging {
  opacity: 0.4;
  transform: scale(0.98);
}
.drag-shake {
  animation: shake 0.4s ease-in-out;
  border-color: #f56c6c !important;
  background: #fef0f0 !important;
}
@keyframes shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-4px); }
  75% { transform: translateX(4px); }
}
.emp-name { font-size: 13px; font-weight: 500; color: #303133; }
.emp-seat { font-size: 11px; color: #909399; }
.assignment-detail { padding: 8px 0; }

.seat.selected {
  background: #67C23A !important;
  color: #fff !important;
  transform: scale(1.08);
  box-shadow: 0 2px 8px rgba(103, 194, 58, 0.4);
}
</style>
