<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">运营总览</h2>
      <el-date-picker v-model="date" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" @change="loadData" />
    </div>

    <el-row :gutter="16">
      <el-col :span="6"><div class="stat-card"><div class="label">今日班次总数</div><div class="value primary">{{ stats.totalShifts || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">总座位数</div><div class="value">{{ stats.totalSeats || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">已安排人数</div><div class="value success">{{ stats.totalOccupied || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">整体满载率</div><div class="value warning">{{ pct(stats.overallLoadRate) }}%</div></div></el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="6"><div class="stat-card"><div class="label">空班次</div><div class="value danger">{{ stats.emptyShifts || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">需求总数</div><div class="value">{{ stats.totalDemands || 0 }}</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">分配率</div><div class="value success">{{ pct(stats.assignmentRate) }}%</div></div></el-col>
      <el-col :span="6"><div class="stat-card"><div class="label">候补人数</div><div class="value warning">{{ stats.waitListCount || 0 }}</div></div></el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="14">
        <el-card shadow="never">
          <template #header><b>各班次满载率</b></template>
          <div ref="loadRateChartRef" style="height:340px"></div>
        </el-card>
      </el-col>
      <el-col :span="10">
        <el-card shadow="never">
          <template #header><b>热门上车点 TOP 5</b></template>
          <div ref="stopChartRef" style="height:340px"></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="24">
        <el-card shadow="never">
          <template #header><b>班次列表</b></template>
          <el-table :data="stats.shiftLoadRates || []" size="small">
            <el-table-column prop="shiftName" label="班次名称" min-width="180" />
            <el-table-column prop="capacity" label="座位数" width="100" align="center" />
            <el-table-column prop="occupied" label="已上座" width="100" align="center" />
            <el-table-column label="满载率" width="180">
              <template #default="{ row }">
                <el-progress :percentage="Math.round(row.loadRate * 100)" :status="loadStatus(row.loadRate)" />
              </template>
            </el-table-column>
            <el-table-column label="加班车" width="100" align="center">
              <template #default="{ row }">
                <el-tag v-if="row.isExtra" type="warning">加班车</el-tag>
                <span v-else>-</span>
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
const stats = ref({})
const loadRateChartRef = ref()
const stopChartRef = ref()

function pct(v) {
  return Math.round((v || 0) * 100)
}
function loadStatus(v) {
  if (v >= 0.8) return 'success'
  if (v >= 0.5) return ''
  return 'exception'
}

async function loadData() {
  const res = await api.get('/statistics', { params: { date: date.value } })
  stats.value = res.data
  await nextTick()
  renderCharts()
}

function renderCharts() {
  if (loadRateChartRef.value) {
    const chart = echarts.init(loadRateChartRef.value)
    chart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 40, right: 20, top: 20, bottom: 60 },
      xAxis: {
        type: 'category',
        data: (stats.value.shiftLoadRates || []).map(s => s.shiftName),
        axisLabel: { rotate: 30, fontSize: 11 }
      },
      yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
      series: [{
        type: 'bar',
        data: (stats.value.shiftLoadRates || []).map(s => Math.round(s.loadRate * 100)),
        itemStyle: { color: '#409EFF', borderRadius: [4,4,0,0] },
        label: { show: true, position: 'top', formatter: '{c}%' }
      }]
    })
  }
  if (stopChartRef.value) {
    const chart = echarts.init(stopChartRef.value)
    const top5 = (stats.value.stopStats || []).slice(0, 5)
    chart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 120, right: 20, top: 20, bottom: 30 },
      xAxis: { type: 'value' },
      yAxis: { type: 'category', data: top5.map(s => s.name || '未命名').reverse() },
      series: [{
        type: 'bar',
        data: top5.map(s => s.count).reverse(),
        itemStyle: { color: '#67C23A', borderRadius: [0,4,4,0] },
        label: { show: true, position: 'right' }
      }]
    })
  }
}

onMounted(loadData)
</script>
