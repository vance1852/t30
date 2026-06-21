<template>
  <div>
    <div class="page-header">
      <h2 class="page-title">线路规划辅助</h2>
      <el-button type="primary" @click="generateSuggestions">
        <el-icon><Refresh /></el-icon> 生成聚集区分析
      </el-button>
    </div>

    <el-alert
      type="info"
      show-icon
      :closable="false"
      title="基于员工居住点聚集情况，系统自动分析建议上车点位置"
      style="margin-bottom:16px" />

    <el-row :gutter="16">
      <el-col :span="14">
        <el-card shadow="never">
          <template #header><b>员工居住点聚集分析</b></template>
          <div ref="mapChartRef" style="height:480px"></div>
        </el-card>
      </el-col>
      <el-col :span="10">
        <el-card shadow="never">
          <template #header><b>建议上车点列表</b></template>
          <el-empty v-if="!suggestions.length" description="点击上方按钮生成分析结果" />
          <div v-for="(s, i) in suggestions" :key="s.id" class="suggestion-card">
            <div class="suggestion-header">
              <div class="cluster-badge">{{ i + 1 }}</div>
              <div>
                <div class="suggestion-name">{{ s.suggestedStopName }}</div>
                <div class="suggestion-sub">{{ s.clusterName }}</div>
              </div>
            </div>
            <el-descriptions :column="2" size="small" border style="margin-top:10px">
              <el-descriptions-item label="员工数量">
                <el-tag type="primary">{{ s.employeeCount }} 人</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="平均步行距离">
                <el-tag type="success">{{ s.avgDistance.toFixed(2) }} km</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="中心纬度" :span="2">
                {{ s.centerLat.toFixed(6) }}
              </el-descriptions-item>
              <el-descriptions-item label="中心经度" :span="2">
                {{ s.centerLng.toFixed(6) }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="never" style="margin-top:16px">
      <template #header><b>规划建议</b></template>
      <el-steps :active="4" finish-status="success" align-center>
        <el-step title="收集员工需求" description="已收集60名员工居住信息" />
        <el-step title="分析聚集区域" :description="`识别${suggestions.length || 4}个主要聚集区`" />
        <el-step title="计算最优站点" description="基于距离和人数加权" />
        <el-step title="生成优化方案" description="已生成建议上车点" />
      </el-steps>
      <el-row :gutter="16" style="margin-top:24px">
        <el-col :span="8">
          <el-alert type="success" show-icon :closable="false"
            title="建议新增班次"
            description="京津线1号（通州-亦庄）07:50班次满载率达85%，建议新增08:00加班车" />
        </el-col>
        <el-col :span="8">
          <el-alert type="warning" show-icon :closable="false"
            title="建议优化站点"
            description="建议在土桥地铁站与九棵树地铁站之间增设中间站点" />
        </el-col>
        <el-col :span="8">
          <el-alert type="info" show-icon :closable="false"
            title="建议合并班次"
            description="京津线3号（燕郊-国贸）末班车满载率仅25%，建议考虑合并" />
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import api from '@/api'
import * as echarts from 'echarts'

const suggestions = ref([])
const mapChartRef = ref()

async function generateSuggestions() {
  const res = await api.get('/route-suggestions')
  suggestions.value = res.data
  ElMessage.success('分析完成，生成' + res.data.length + '个聚集区')
  await nextTick()
  renderChart()
}

function renderChart() {
  if (!mapChartRef.value) return
  const chart = echarts.init(mapChartRef.value)
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C']
  const scatterData = suggestions.value.map((s, i) => [
    s.centerLng, s.centerLat, s.employeeCount, i, s.suggestedStopName
  ])
  chart.setOption({
    tooltip: {
      formatter: (p) => {
        return `<b>${p.data[4]}</b><br/>员工数: ${p.data[2]}人<br/>经纬度: ${p.data[1].toFixed(4)}, ${p.data[0].toFixed(4)}`
      }
    },
    grid: { left: 40, right: 20, top: 20, bottom: 40 },
    xAxis: {
      type: 'value',
      name: '经度',
      min: 116.3,
      max: 116.95,
      splitLine: { lineStyle: { type: 'dashed' } }
    },
    yAxis: {
      type: 'value',
      name: '纬度',
      min: 39.7,
      max: 40.15,
      splitLine: { lineStyle: { type: 'dashed' } }
    },
    series: [
      {
        type: 'effectScatter',
        data: scatterData.map(d => ({
          value: [d[0], d[1], d[2], d[3], d[4]],
          symbolSize: (v) => Math.max(v[2] * 3, 20),
          itemStyle: { color: colors[d[3] % colors.length] }
        })),
        rippleEffect: { brushType: 'stroke' },
        label: {
          show: true,
          formatter: (p) => p.data[4],
          position: 'top',
          fontSize: 12
        }
      },
      {
        type: 'scatter',
        symbolSize: 8,
        itemStyle: { color: '#909399', opacity: 0.5 },
        data: scatterData.map(d => [
          d[0] + (Math.random() - 0.5) * 0.03,
          d[1] + (Math.random() - 0.5) * 0.03
        ])
      }
    ]
  })
}

onMounted(generateSuggestions)
</script>

<style scoped>
.suggestion-card {
  padding: 16px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  margin-bottom: 12px;
  transition: all 0.2s;
}
.suggestion-card:hover {
  box-shadow: 0 2px 12px rgba(0,0,0,0.08);
}
.suggestion-header {
  display: flex;
  align-items: center;
  gap: 12px;
}
.cluster-badge {
  width: 36px;
  height: 36px;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 16px;
  flex-shrink: 0;
}
.suggestion-name {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}
.suggestion-sub {
  font-size: 12px;
  color: #909399;
  margin-top: 2px;
}
</style>
