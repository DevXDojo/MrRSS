import { nextTick, onMounted, onUnmounted, watch } from 'vue';
import { closeTopModal, openModalCount } from './useModalClose';

// Add history only for open reader/drawer/modal layers. The list remains a normal
// browser entry, so a further Back can leave the application.
export function useMobileBackButton(
  layerCount: () => number,
  closeLayer: () => void,
  enabled: () => boolean
) {
  // WebView can skip pushState entries made without a recent user gesture.
  // Android asks the active UI directly, including on large touch screens.
  if (document.querySelector('meta[name="mrrss-mobile"][content="android"]')) {
    const onNativeBack = (event: Event) => {
      if (closeTopModal()) {
        event.preventDefault();
      } else if (layerCount()) {
        event.preventDefault();
        closeLayer();
      }
    };
    onMounted(() => window.addEventListener('mrrss-native-back', onNativeBack));
    onUnmounted(() => window.removeEventListener('mrrss-native-back', onNativeBack));
    return;
  }

  const session = `${Date.now()}-${Math.random()}`;
  let depth = 0;
  let navigating = false;
  let mounted = false;
  const desiredDepth = () => (enabled() ? layerCount() + openModalCount.value : 0);
  const reconcile = () => {
    if (!mounted || navigating) return;
    const desired = desiredDepth();
    if (desired < depth) {
      navigating = true;
      history.go(desired - depth);
    } else {
      while (depth < desired) {
        depth++;
        history.pushState({ ...history.state, mrrssMobile: { session, depth } }, '');
      }
    }
  };
  const onPopState = async (event: PopStateEvent) => {
    const marker = event.state?.mrrssMobile;
    const target = marker?.session === session ? marker.depth : 0;
    if (!depth && !navigating) return;
    const programmatic = navigating;
    navigating = true;
    depth = target;
    // Await each unmount before closing the next layer.
    while (!programmatic && desiredDepth() > target) {
      const before = desiredDepth();
      if (!closeTopModal()) closeLayer();
      await nextTick();
      if (desiredDepth() >= before) break;
    }
    navigating = false;
    reconcile();
  };
  watch(desiredDepth, reconcile, { flush: 'post' });
  onMounted(() => {
    mounted = true;
    window.addEventListener('popstate', onPopState);
    reconcile();
  });
  onUnmounted(() => {
    mounted = false;
    window.removeEventListener('popstate', onPopState);
  });
}
