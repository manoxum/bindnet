package com.bindnet.node.net

import android.content.Context
import android.net.wifi.WifiManager
import android.os.Build

/**
 * Mantém o Wi-Fi desperto enquanto o celular espera ser encontrado: em poupança
 * de energia, demora segundos a responder e o computador desiste antes.
 */
class AwakeWifi(context: Context) {
    private val lock = context.applicationContext.getSystemService(WifiManager::class.java).createWifiLock(mode(), "bindnet:visivel").apply {
        setReferenceCounted(false)
    }

    fun set(awake: Boolean) = if (awake) lock.acquire() else lock.release()

    @Suppress("DEPRECATION")
    private fun mode() =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) WifiManager.WIFI_MODE_FULL_LOW_LATENCY else WifiManager.WIFI_MODE_FULL_HIGH_PERF
}
