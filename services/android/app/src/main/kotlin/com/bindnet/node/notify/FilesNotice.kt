package com.bindnet.node.notify

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.net.Uri
import com.bindnet.node.MainActivity
import com.bindnet.node.R
import com.bindnet.node.core.files.PhoneFile
import com.bindnet.node.core.pairing.ProtocolJson
import kotlinx.serialization.encodeToString

/** Uma notificação por ficheiro do computador, que se responde sem abrir o app. */
class FilesNotice(private val context: Context) {
    private val manager = context.getSystemService(NotificationManager::class.java).apply {
        createNotificationChannel(NotificationChannel(REQUESTS, "Pedidos e ficheiros por aceitar", NotificationManager.IMPORTANCE_HIGH))
        createNotificationChannel(NotificationChannel(DONE, "Ficheiros recebidos", NotificationManager.IMPORTANCE_DEFAULT))
        // O canal antigo não podia subir de importância.
        deleteNotificationChannel("files")
    }
    private val refused = context.getSharedPreferences("notices", Context.MODE_PRIVATE)

    fun isRefused(id: String): Boolean = id in refusedIds()

    fun refuse(id: String) {
        // Só as recusas recentes: os ficheiros antigos saem da lista do computador.
        refused.edit().putStringSet(KEY, (refusedIds().toList().takeLast(LIMIT) + id).toSet()).apply()
        cancel(id)
    }

    private fun refusedIds(): Set<String> = refused.getStringSet(KEY, emptySet()).orEmpty()

    fun offer(file: PhoneFile, peer: String) = post(
        file.id,
        builder(REQUESTS, "${file.from.ifEmpty { peer }} quer enviar um ficheiro", file.name)
            .addAction(action("Receber", broadcast(NoticeReceiver.ACCEPT_FILE, file)))
            .addAction(action("Recusar", broadcast(NoticeReceiver.REFUSE_FILE, file))),
    )

    fun receiving(file: PhoneFile) = post(file.id, builder(DONE, "A receber…", file.name).setProgress(0, 0, true).setOnlyAlertOnce(true))

    fun failed(file: PhoneFile, error: String) = post(
        file.id,
        builder(REQUESTS, "Não foi possível receber ${file.name}", error)
            .addAction(action("Tentar de novo", broadcast(NoticeReceiver.ACCEPT_FILE, file))),
    )

    /** Tocar abre o ficheiro guardado. */
    fun saved(id: String, name: String, type: String, uri: Uri) {
        val view = Intent(Intent.ACTION_VIEW).setDataAndType(uri, type).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
        val open = PendingIntent.getActivity(context, id.hashCode(), view, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        post(id, builder(DONE, "Ficheiro recebido", name).setContentIntent(open))
    }

    fun cancel(id: String) = manager.cancel(id, ID)

    /** Tira os avisos de ficheiros que o computador já não oferece. */
    fun keep(ids: Set<String>) =
        manager.activeNotifications.filter { it.id == ID && it.tag !in ids }.forEach { manager.cancel(it.tag, ID) }

    private fun builder(channel: String, title: String, text: String): Notification.Builder {
        val open = Intent(context, MainActivity::class.java).setAction(MainActivity.SHOW_FILES)
        return Notification.Builder(context, channel)
            .setSmallIcon(R.drawable.ic_status)
            .setContentTitle(title)
            .setContentText(text)
            .setContentIntent(PendingIntent.getActivity(context, 2, open, PendingIntent.FLAG_IMMUTABLE))
            .setAutoCancel(true)
    }

    private fun post(id: String, builder: Notification.Builder) = manager.notify(id, ID, builder.build())

    private fun action(label: String, intent: PendingIntent) = Notification.Action.Builder(null, label, intent).build()

    private fun broadcast(action: String, file: PhoneFile): PendingIntent {
        // O ficheiro segue no pedido: a notificação pode sobreviver ao processo do app.
        val intent = Intent(context, NoticeReceiver::class.java).setAction(action)
            .setData(Uri.fromParts("bindnet-file", file.id, null))
            .putExtra(NoticeReceiver.FILE, ProtocolJson.encodeToString(file))
        return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
    }

    private companion object {
        const val ID = 2
        const val REQUESTS = "requests"
        const val DONE = "received"
        const val KEY = "refused"
        const val LIMIT = 300
    }
}
