package com.bindnet.node

import android.app.Activity
import android.app.ActivityManager
import android.content.Intent
import android.net.Uri
import com.bindnet.node.vpn.BindnetVpnService

/** Os serviços que se abrem no navegador e o que muda no app quando a ligação liga. */
internal class ServiceOpener(
    private val activity: Activity,
    private val show: (Intent) -> Unit,
    private val connect: () -> Unit,
) {
    private var pending: String? = null

    /** A ligação mudou: acerta os recentes e abre o serviço que esperava por ela. */
    fun connection(running: Boolean) {
        keepOutOfRecents(running)
        if (running) pending?.let(::open)
    }

    /**
     * Ligado, o app não aparece nos recentes: há telefones (TCL) que forçam a paragem
     * de quem é limpo dali, e parado não recebe avisos até ser aberto.
     */
    fun keepOutOfRecents(connected: Boolean) =
        activity.getSystemService(ActivityManager::class.java).appTasks.forEach { it.setExcludeFromRecents(connected) }

    /** Um serviço só resolve com a ligação ligada: liga primeiro e abre a seguir. */
    fun open(name: String) {
        if (BindnetVpnService.connection.value.running) {
            pending = null
            show(Intent(Intent.ACTION_VIEW, Uri.parse("https://$name/")))
        } else {
            pending = name
            connect()
        }
    }
}
