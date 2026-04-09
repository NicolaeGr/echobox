export default {
  mount(el) {
    const initialData = el.dataset.initial || "[]";
    let paths = [];
    try {
      paths = JSON.parse(initialData);
    } catch (e) {
      console.error("Failed to parse initial sync data", e);
    }

    // Logic for sync prompt
    const syncState = Alpine.reactive({
      syncing: el.dataset.isSyncing === "true",
      processed: 0,
      total: 0,
      current: "Connecting...",
      notFound: [],
      paths: paths,
    });

    // Store state on element so x-data can access it
    el._syncState = syncState;

    const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${wsProtocol}//${window.location.host}/ws/sync`;
    const ws = new WebSocket(wsUrl);

    ws.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        if (data.status === "syncing") {
          syncState.syncing = true;
          syncState.total = data.total;
          syncState.processed = data.processed;
          syncState.current = data.current;
        } else if (data.status === "done") {
          syncState.syncing = true;
          syncState.total = data.total;
          syncState.processed = data.processed;
          syncState.notFound = data.not_found || [];
          syncState.current = "Finished!";
        }
      } catch (err) {
        console.error("WS parse error", err);
      }
    };

    el._syncWs = ws;

    // Helper functions
    el._startSync = () => {
      if (syncState.paths.length === 0) return;
      syncState.syncing = true;
      fetch("/dashboard/sync", {
        method: "POST",
        body: JSON.stringify(syncState.paths),
        headers: { "Content-Type": "application/json" },
      });
    };
  },

  unmount(el) {
    if (el._syncWs) {
      el._syncWs.close();
    }
  },
};
