import { ref } from 'vue'
import {
  DeleteConnection,
  ListConnections,
  ListRemoteModels,
  SaveConnection,
  SetDefaultConnection,
  TestConnection,
} from '../../wailsjs/go/main/App'
import type { types } from '../../wailsjs/go/models'
import type { ConnectionTestResult, ModelConnection, RemoteModel } from '../shared/types'

// wailsjs/go/models.ts sinh class ModelConnection có method convertValues (vì availableModels
// là mảng struct) — object thuần từ shared/types.ts không khớp cấu trúc đó, nên cast ở biên IPC.
function toWailsConnection(conn: ModelConnection): types.ModelConnection {
  return conn as unknown as types.ModelConnection
}

/**
 * Composable quản lý CRUD kết nối model/provider qua IPC thật (S-02).
 * Dùng cho tab "Model & Provider" của CaiDatView (S-01/S-03).
 */
export function useConnections() {
  const connections = ref<ModelConnection[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function refresh() {
    loading.value = true
    error.value = null
    try {
      connections.value = await ListConnections()
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  async function save(conn: ModelConnection) {
    const saved = await SaveConnection(toWailsConnection(conn))
    await refresh()
    return saved
  }

  async function remove(id: number) {
    await DeleteConnection(id)
    await refresh()
  }

  async function setDefault(id: number) {
    await SetDefaultConnection(id)
    await refresh()
  }

  async function testConnection(conn: ModelConnection): Promise<ConnectionTestResult> {
    return TestConnection(toWailsConnection(conn))
  }

  async function listRemoteModels(conn: ModelConnection): Promise<RemoteModel[]> {
    return ListRemoteModels(toWailsConnection(conn))
  }

  return {
    connections,
    loading,
    error,
    refresh,
    save,
    remove,
    setDefault,
    testConnection,
    listRemoteModels,
  }
}
