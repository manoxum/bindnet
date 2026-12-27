package com.bindnet.node.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.R
import com.bindnet.node.core.control.Session
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.answer
import com.bindnet.node.model.confirm
import com.bindnet.node.model.connectAsked
import com.bindnet.node.model.dismissProposal
import com.bindnet.node.model.showFiles
import com.bindnet.node.ui.computer.ComputerScreen
import com.bindnet.node.ui.control.AgreementScreen
import com.bindnet.node.ui.files.FilesScreen
import com.bindnet.node.ui.home.HomeScreen
import com.bindnet.node.ui.pairing.ComputerRequestDialog
import com.bindnet.node.ui.pairing.PairScreen
import com.bindnet.node.ui.pairing.PendingScreen
import com.bindnet.node.ui.pairing.ProposalDialog
import com.bindnet.node.ui.portal.PortalScreen
import com.bindnet.node.ui.services.ServicesScreen
import com.bindnet.node.ui.vpn.VpnScreen

private enum class Stage { PAIR, PENDING, PAIRED }

@Composable
fun NodeScreen(model: NodeViewModel, actions: NodeActions) {
    val state by model.node.current.collectAsStateWithLifecycle()
    val ui by model.ui.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var tab by rememberSaveable { mutableStateOf(Tab.HOME) }
    val stage = state.pairing.let { if (it == null) Stage.PAIR else if (it.active) Stage.PAIRED else Stage.PENDING }

    LaunchedEffect(ui.message) {
        ui.message?.let {
            snackbar.showSnackbar(it, withDismissAction = true)
            model.messageShown()
        }
    }
    LaunchedEffect(ui.connectNow) {
        if (ui.connectNow) {
            model.connectAsked()
            actions.connect()
        }
    }
    LaunchedEffect(ui.showFiles, stage) {
        if (ui.showFiles && stage == Stage.PAIRED) {
            tab = Tab.FILES
            model.showFiles(false)
        }
    }
    LaunchedEffect(stage) { if (stage != Stage.PAIRED) tab = Tab.HOME }

    Scaffold(
        snackbarHost = { SnackbarHost(snackbar) },
        bottomBar = {
            AnimatedVisibility(stage == Stage.PAIRED, enter = slideInVertically { it }, exit = slideOutVertically { it }) {
                NavigationBar(containerColor = MaterialTheme.colorScheme.surfaceContainerLow) {
                    Tab.entries.filter { it.inBar }.forEach { item ->
                        NavigationBarItem(tab == item || (!tab.inBar && item == Tab.HOME), { tab = item }, { Icon(item.icon, null) }, label = { Text(item.label, maxLines = 1, softWrap = false) })
                    }
                }
            }
        },
    ) { padding ->
        Box(Modifier.fillMaxSize().padding(padding)) {
            AnimatedContent(
                stage to tab,
                transitionSpec = {
                    val direction = if (targetState.second >= initialState.second) 1 else -1
                    (fadeIn() + slideInHorizontally { direction * it / 8 }) togetherWith fadeOut()
                },
                label = "ecrã",
            ) { (shown, page) ->
                val pairing = state.pairing
                when {
                    shown == Stage.PAIR || pairing == null -> PairScreen(model, ui, actions)
                    shown == Stage.PENDING -> PendingScreen(model, pairing, ui)
                    page == Tab.HOME -> HomeScreen(model, state, pairing, ui, actions) { tab = it }
                    page == Tab.SERVICES -> ServicesScreen(model, state, pairing, actions)
                    page == Tab.VPN -> VpnScreen(model, state, pairing, ui)
                    page == Tab.PORTAL -> PortalScreen(model, pairing, ui, actions)
                    page == Tab.FILES -> FilesScreen(model, pairing, actions) { tab = Tab.HOME }
                    page == Tab.CONTROL -> AgreementScreen(model.control, pairing, Session.CONTROL) { tab = Tab.HOME }
                    page == Tab.DISPLAY -> AgreementScreen(model.control, pairing, Session.DISPLAY) { tab = Tab.HOME }
                    else -> ComputerScreen(model, pairing, ui, actions) { tab = it }
                }
            }
            if (ui.busy) LinearProgressIndicator(Modifier.fillMaxWidth())
        }
    }
    val incoming by model.node.incoming.collectAsStateWithLifecycle()
    incoming?.takeIf { stage == Stage.PAIR }?.let { request ->
        ComputerRequestDialog(request, { model.answer(request, true) }, { model.answer(request, false) })
    }
    ui.proposal?.let { ProposalDialog(it, model::confirm, model::dismissProposal) }
}

/** Enquanto o estado cifrado é lido do aparelho. */
@Composable
fun SplashScreen() = Box(Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background), Alignment.Center) {
    Image(painterResource(R.drawable.ic_logo), "Bindnet", Modifier.size(96.dp))
}
