export default {
  init() {
    console.log("Player module initialized");
  },
  mount(el) {
    console.log("Player module mounted on", el);
    // Any logic specific to the element...
  },
  unmount(el) {
    console.log("Player module unmounted from", el);
  },
  cleanup() {
    console.log("Player module cleaned up");
  }
};
