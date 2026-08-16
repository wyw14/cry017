<script setup lang="ts">
import type { Poll } from '../types'
defineProps<{ polls: Poll[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="poll in polls" :key="poll.id" :span="8">
      <el-poll class="idea-poll">
        <template #header><strong>{{ poll.title }}</strong></template>
        <p>{{ poll.body }}</p>
        <el-tag>{{ poll.visibility }}</el-tag>
        <el-tag type="success">{{ poll.status }}</el-tag>
      </el-poll>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-poll { margin-bottom: 16px; min-height: 180px }</style>
