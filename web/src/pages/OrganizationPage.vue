<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import PollBoard from '../components/PollBoard.vue'
import { usePollsStore } from '../stores/polls'
const route = useRoute()
const polls = usePollsStore()
onMounted(() => polls.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作组织</h1><el-input v-model="polls.query" placeholder="搜索标题、正文或标签" @keyup.enter="polls.search(String(route.params.id))"/></header><PollBoard :polls="polls.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
