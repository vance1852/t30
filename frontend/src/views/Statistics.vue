<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">数据统计</h2>
      <el-date-picker v-model="date" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" @change="loadData" />
    </div>

    <el-row :gutter="16">
      <el-col :span="6"><div class="stat-card"><div class="label">总班次</div><div class="value primary">{{ s.totalShifts || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">总座位数</div><div class="value">{{ s.totalSeats || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">上座人数</div><div class="value success">{{ s.totalOccupied || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">平均满载率</div><div class="value warning">{{ pct(s.avgLoadRate) }}%</div></div></el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="6"><div class="stat-card"><div class="label">空班次</div><div class="value danger">{{ s.emptyShifts || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">空座最多班次</div><div class="value" style="font-size:20px">{{ s.maxEmptyShift || '-' }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">总行驶里程</div><div class="value">{{ (s.totalDistance || 0).toFixed(1) }} km</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">通勤总成本</div><div class="value primary">¥ {{ (s.totalCost || 0).toFixed(2) }}</div></div></el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="12">
        <el-card shadow="never">
          <template #header><b>各班次满载率对比</b></template>
          <div ref="barChartRef" style="height:360px"></div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card shadow="never">
          <template #header><b>热门上车点排行</b></template>
          <div ref="barHChartRef" style="height:360px"></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="12">
        <el-card shadow="never">
          <template #header><b>座位占用分布</b></template>
          <div ref="pieChartRef" style="height:340px"></div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card shadow="never">
          <template #header><b>班次座位详情</b></template>
          <el-table :data="s.shiftLoadRates || []" size="small">
            <el-table-column prop="shiftName" label="班次" min-width="180" />
            <el-table-column prop="capacity" label="座位" width="70" align="center" />
            <el-table-column prop="occupied" label="上座" width="70" align="center" />
            <el-table-column label="满载率" width="170">
              <template #default="{ row }">
                <el-progress :percentage="Math.round(row.loadRate * 100)" :status="statusOf(row.loadRate)" />
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import api from '@/api'
import * as echarts from 'echarts'

const date = ref('2026-06-22')
const s = ref({})
const barChartRef = ref()
const barHChartRef = ref()
const pieChartRef = ref()

function pct(v) { return Math.round((v || 0) * 100) }
function statusOf(v) {
  if (v >= 0.8) return 'success'
  if (v >= 0.5) return ''
  return 'exception'
}

async function loadData() {
  const res = await api.get('/statistics', { params: { date: date.value } })
  s.value = res.data
  await nextTick()
  renderCharts()
}

function renderCharts() {
  if (barChartRef.value) {
    const chart = echarts.init(barChartRef.value)
    chart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 40, right: 20, top: 20, bottom: 60 },
      xAxis: {
        type: 'category',
        data: (s.value.shiftLoadRates || []).map(x => x.shiftName),
        axisLabel: { rotate: 30, fontSize: 11 }
      },
      yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
      series: [{
        type: 'bar',
        data: (s.value.shiftLoadRates || []).map(x => Math.round(x.loadRate * 100)),
        itemStyle: {
          color: (params) => {
            const v = params.value
            return v >= 80 ? '#67C23A' : v >= 50 ? '#409EFF' : '#F56C6C'
          },
          borderRadius: [4, 4, 0, 0]
        },
        label: { show: true, position: 'top', formatter: '{c}%' }
      }]
    })
  }
  if (barHChartRef.value) {
    const chart = echarts.init(barHChartRef.value)
    const top = (s.value.stopStats || []).slice(0, 10)
    chart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 130, right: 40, top: 20, bottom: 30 },
      xAxis: { type: 'value' },
      yAxis: { type: 'category', data: top.map(x => x.name || '未命名').reverse() },
      series: [{
        type: 'bar',
        data: top.map(x => x.count).reverse(),
        itemStyle: { color: '#E6A23C', borderRadius: [0, 4, 4, 0] },
        label: { show: true, position: 'right' }
      }]
    })
  }
  if (pieChartRef.value) {
    const chart = echarts.init(pieChartRef.value)
    const occupied = s.value.totalOccupied || 0
    const total = s.value.totalSeats || 1
    chart.setOption({
      tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
      legend: { bottom: 0 },
      series: [{
        type: 'pie',
        radius: ['45%', '72%'],
        avoidLabelOverlap: false,
        label: { show: true, formatter: '{b}\n{d}%' },
        data: [
          { value: occupied, name: '已上座', itemStyle: { color: '#67C23A' } },
          { value: Math.max(total - occupied, 0), name: '空座位', itemStyle: { color: '#909399' } }
        ]
      }]
    })
  }
}

onMounted(loadData)
</script>
