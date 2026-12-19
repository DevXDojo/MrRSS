import {
  ref,
  shallowRef,
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  type Ref,
  type CSSProperties,
} from 'vue';
import type { SelectOption } from '@/types/select';
import { mobileControls } from './useReaderLayout';

// Global state to track currently open dropdown
let closeOpenDropdown: (() => void) | undefined;

interface UseSelectOptions {
  isOpen: Ref<boolean>;
  position?: Ref<'bottom' | 'top' | 'auto'>;
  width?: Ref<string>;
  maxWidth?: Ref<string>;
  maxHeight?: Ref<string>;
  // User-provided desired max height (can be CSS value like 'max-h-60')
  desiredMaxHeight?: Ref<string>;
}

interface DropdownPositionStyle extends CSSProperties {}

export function useSelect(options: UseSelectOptions) {
  const selectedIndex = ref(-1);
  const sheet = ref(false);
  const sheetTitle = ref('');
  const triggerRef = ref<HTMLElement>();
  const dropdownRef = ref<HTMLElement>();
  const shouldTeleport = ref(false);
  const teleportTarget = shallowRef<HTMLElement | string>('body');
  const dropdownPositionStyle = ref<CSSProperties>({
    position: 'absolute',
    left: '0px',
    top: '0px',
    width: '0px',
    zIndex: '50',
  });

  // Reset selected index
  function resetIndex() {
    selectedIndex.value = -1;
  }

  // Register this dropdown as the open one
  function registerAsOpen() {
    if (closeOpenDropdown === closeDropdown) return;
    closeOpenDropdown?.();
    closeOpenDropdown = closeDropdown;
    sheet.value = mobileControls.value || window.innerWidth < 768;
    if (sheet.value) {
      const trigger = triggerRef.value;
      const field = trigger?.closest('.select-container')?.parentElement;
      sheetTitle.value =
        trigger?.closest<HTMLElement>('[data-setting-label]')?.dataset.settingLabel ||
        trigger?.getAttribute('aria-label') ||
        field?.querySelector(':scope > label')?.textContent?.trim() ||
        '';
      void nextTick(() => dropdownRef.value?.querySelector('.selected')?.scrollIntoView?.({ block: 'nearest' }));
    }
  }

  // Unregister this dropdown
  function unregisterAsOpen() {
    if (closeOpenDropdown === closeDropdown) closeOpenDropdown = undefined;
  }

  function closeDropdown() {
    options.isOpen.value = false;
    resetIndex();
    unregisterAsOpen();
    cleanupScrollListener();
  }

  function handleNavigation(
    event: KeyboardEvent,
    items: readonly SelectOption[],
    choose: (option: SelectOption) => void,
    toggle: () => void
  ) {
    if (event.isComposing || event.defaultPrevented) return;
    if (options.isOpen.value && (event.key === 'Escape' || event.key === 'Tab')) {
      closeDropdown();
      triggerRef.value?.focus({ preventScroll: true });
      if (event.key === 'Escape') {
        event.preventDefault();
        event.stopPropagation();
      }
      return;
    }
    const move = event.key === 'ArrowDown' ? 1 : event.key === 'ArrowUp' ? -1 : 0;
    if (move) {
      event.preventDefault();
      if (!options.isOpen.value) toggle();
      const enabled = items
        .map((item, index) => (item.disabled ? -1 : index))
        .filter((index) => index >= 0);
      const current = enabled.indexOf(selectedIndex.value);
      if (enabled.length) {
        const next =
          current < 0
            ? move > 0
              ? 0
              : enabled.length - 1
            : (current + move + enabled.length) % enabled.length;
        selectedIndex.value = enabled[next];
        void nextTick(() =>
          dropdownRef.value
            ?.querySelectorAll('.select-option')
            [enabled[next]]?.scrollIntoView?.({ block: 'nearest' })
        );
      }
    } else if (
      options.isOpen.value &&
      (event.key === 'Enter' || (event.key === ' ' && event.target === triggerRef.value))
    ) {
      const item = items[selectedIndex.value];
      if (item && !item.disabled) {
        event.preventDefault();
        choose(item);
      }
    }
  }

  // Click outside to close
  function handleClickOutside(event: MouseEvent) {
    if (sheet.value) return;
    if (
      options.isOpen.value &&
      triggerRef.value &&
      dropdownRef.value &&
      !triggerRef.value.contains(event.target as Node) &&
      !dropdownRef.value.contains(event.target as Node)
    ) {
      closeDropdown();
    }
  }

  // Close dropdown when context menu is triggered
  function handleContextMenu(event: Event) {
    if (sheet.value) return;
    if (options.isOpen.value) {
      // Check if context menu is triggered outside the dropdown
      if (
        triggerRef.value &&
        dropdownRef.value &&
        !triggerRef.value.contains(event.target as Node) &&
        !dropdownRef.value.contains(event.target as Node)
      ) {
        closeDropdown();
      }
    }
  }

  // Close dropdown on mousedown (before click, works better with modals)
  function handleMouseDown(event: MouseEvent) {
    if (sheet.value) return;
    if (
      options.isOpen.value &&
      triggerRef.value &&
      dropdownRef.value &&
      !triggerRef.value.contains(event.target as Node) &&
      !dropdownRef.value.contains(event.target as Node)
    ) {
      closeDropdown();
    }
  }

  // Mouse leaves dropdown area - reset hover state
  function handleMouseLeave() {
    if (options.isOpen.value) {
      selectedIndex.value = -1;
    }
  }

  // Parse CSS max-height value to pixels
  function parseMaxHeight(value: string | undefined): number {
    if (!value) return 240; // default

    // Handle Tailwind classes like 'max-h-60'
    const tailwindMatch = value.match(/max-h-(\d+)/);
    if (tailwindMatch) {
      const num = parseInt(tailwindMatch[1], 10);
      return num * 4; // Tailwind spacing: 1 = 0.25rem = 4px (assuming base 16px)
    }

    // Handle pixel values like '240px'
    const pixelMatch = value.match(/(\d+)px/);
    if (pixelMatch) {
      return parseInt(pixelMatch[1], 10);
    }

    // Handle rem values like '15rem'
    const remMatch = value.match(/([\d.]+)rem/);
    if (remMatch) {
      return parseFloat(remMatch[1]) * 16;
    }

    return 240; // default
  }

  // Find the scrollable container and modal boundaries
  function findContainerBounds() {
    if (!triggerRef.value) return null;

    let element: HTMLElement | null = triggerRef.value;
    let scrollableContainer: HTMLElement | null = null;
    const modalContent = element.closest<HTMLElement>('[data-modal-open="true"]');

    // Walk up the DOM tree to find relevant containers
    while (element && element !== document.body && element !== modalContent) {
      // Check if this is a scrollable container
      const style = window.getComputedStyle(element);
      const isScrollable =
        (style.overflowY === 'auto' || style.overflowY === 'scroll' || style.overflow === 'auto') &&
        element !== triggerRef.value;

      if (isScrollable && !scrollableContainer) {
        scrollableContainer = element;
        break;
      }

      element = element.parentElement;
    }

    // Render outside the scrolling body, but inside the modal backdrop so
    // nested modals keep their own stacking order. Absolute descendants inside
    // the scroll body can change its scrollHeight merely by opening a menu.
    const useTeleport = scrollableContainer !== null || modalContent !== null;
    return { scrollableContainer, modalContent, useTeleport };
  }

  // Calculate dropdown position when opened
  function updateDropdownPosition() {
    if (sheet.value || !options.isOpen.value || !triggerRef.value) return;

    const triggerRect = triggerRef.value.getBoundingClientRect();
    const viewportHeight = window.innerHeight;
    const viewportWidth = window.innerWidth;

    // Get desired max height from user or use default
    const desiredMaxHeight = parseMaxHeight(options.desiredMaxHeight?.value);
    const margin = 4; // margin between trigger and dropdown

    // Find container bounds
    const bounds = findContainerBounds();

    // Update teleport flag
    shouldTeleport.value = bounds?.useTeleport || false;
    teleportTarget.value = bounds?.modalContent || 'body';

    const preferredPosition = options.position?.value || 'bottom';
    let position: 'top' | 'bottom' = preferredPosition === 'top' ? 'top' : 'bottom';

    // Calculate available space considering containers
    let spaceBelow: number;
    let spaceAbove: number;

    if (bounds?.scrollableContainer) {
      const containerRect = bounds.scrollableContainer.getBoundingClientRect();
      // Space within the scrollable container
      spaceBelow = containerRect.bottom - triggerRect.bottom - margin;
      spaceAbove = triggerRect.top - containerRect.top - margin;
    } else {
      // Fall back to viewport
      spaceBelow = viewportHeight - triggerRect.bottom - margin;
      spaceAbove = triggerRect.top - margin;
    }

    // Auto-detect position based on available space
    if (preferredPosition === 'auto') {
      position = spaceAbove > spaceBelow ? 'top' : 'bottom';
    } else if (
      position === 'bottom' &&
      spaceBelow < Math.min(100, desiredMaxHeight) &&
      spaceAbove > spaceBelow
    ) {
      position = 'top';
    } else if (
      position === 'top' &&
      spaceAbove < Math.min(100, desiredMaxHeight) &&
      spaceBelow > spaceAbove
    ) {
      position = 'bottom';
    }

    // Calculate max height based on available space and desired max height
    const maxHeight = Math.max(
      0,
      Math.floor(Math.min(desiredMaxHeight, position === 'bottom' ? spaceBelow : spaceAbove))
    );

    const width = triggerRect.width;

    if (shouldTeleport.value) {
      const modal = bounds?.modalContent;
      const modalRect = modal?.getBoundingClientRect();
      const left = Math.max(margin, Math.min(triggerRect.left, viewportWidth - width - margin));
      dropdownPositionStyle.value = {
        position: modal ? 'absolute' : 'fixed',
        left: `${left - (modalRect?.left || 0)}px`,
        width: `${Math.min(width, viewportWidth - 2 * margin)}px`,
        maxHeight: `${maxHeight}px`,
        zIndex: '50',
        ...(position === 'bottom'
          ? { top: `${triggerRect.bottom + margin - (modalRect?.top || 0)}px` }
          : { bottom: `${(modalRect?.bottom ?? viewportHeight) - triggerRect.top + margin}px` }),
      };
      return;
    }

    // Use absolute positioning (within modal's stacking context)
    dropdownPositionStyle.value = {
      position: 'absolute',
      left: '0',
      width: '100%',
      maxHeight: `${maxHeight}px`,
      zIndex: '50',
    };

    // Set top/bottom positioning using margin
    if (position === 'bottom') {
      dropdownPositionStyle.value.top = '100%';
      dropdownPositionStyle.value.marginTop = `${margin}px`;
    } else {
      // Position above trigger - use negative top margin
      dropdownPositionStyle.value.bottom = '100%';
      dropdownPositionStyle.value.marginBottom = `${margin}px`;
      dropdownPositionStyle.value.top = 'auto';
    }
  }

  // Width class
  const widthClass = computed(() => {
    if (options.width?.value) {
      switch (options.width.value) {
        case 'sm':
          return 'w-20 sm:w-24';
        case 'md':
          return 'w-32 sm:w-48';
        case 'lg':
          return 'w-48 sm:w-64';
        default:
          return options.width.value;
      }
    }
    return 'w-full';
  });

  // Max width style
  const maxWidthStyle = computed(() => {
    if (options.maxWidth?.value) {
      return { maxWidth: options.maxWidth.value };
    }
    return {};
  });

  // Max height style for dropdown
  const maxHeightStyle = computed(() => {
    if (options.maxHeight?.value) {
      return { maxHeight: options.maxHeight.value };
    }
    return {};
  });

  // Handle scroll to update position
  function handleScroll() {
    if (options.isOpen.value) {
      updateDropdownPosition();
    }
  }

  // Handle window resize
  function handleResize() {
    if (options.isOpen.value) {
      updateDropdownPosition();
    }
  }

  // Store scrollable container reference for proper event handling
  let scrollableContainerForEvents: HTMLElement | null = null;

  // Set up scroll listener on the proper container when dropdown opens
  function setupScrollListener() {
    if (sheet.value) return;
    // Clean up previous listener
    if (scrollableContainerForEvents) {
      scrollableContainerForEvents.removeEventListener('scroll', handleScroll);
      scrollableContainerForEvents = null;
    }

    // Find and listen to the scrollable container
    const bounds = findContainerBounds();
    if (bounds?.scrollableContainer) {
      scrollableContainerForEvents = bounds.scrollableContainer;
      scrollableContainerForEvents.addEventListener('scroll', handleScroll);
    }
  }

  // Clean up scroll listener
  function cleanupScrollListener() {
    if (scrollableContainerForEvents) {
      scrollableContainerForEvents.removeEventListener('scroll', handleScroll);
      scrollableContainerForEvents = null;
    }
  }

  onMounted(() => {
    document.addEventListener('click', handleClickOutside);
    document.addEventListener('contextmenu', handleContextMenu);
    // Use mousedown in capture phase to close dropdown before click propagation stops
    document.addEventListener('mousedown', handleMouseDown, true);
    window.addEventListener('resize', handleResize);
  });

  onUnmounted(() => {
    document.removeEventListener('click', handleClickOutside);
    document.removeEventListener('contextmenu', handleContextMenu);
    document.removeEventListener('mousedown', handleMouseDown, true);
    window.removeEventListener('resize', handleResize);
    cleanupScrollListener();
    unregisterAsOpen();
  });

  return {
    sheet,
    sheetTitle,
    closeDropdown,
    selectedIndex,
    triggerRef,
    dropdownRef,
    dropdownPositionStyle,
    widthClass,
    maxWidthStyle,
    maxHeightStyle,
    shouldTeleport,
    teleportTarget,
    resetIndex,
    registerAsOpen,
    unregisterAsOpen,
    handleNavigation,
    handleMouseLeave,
    updateDropdownPosition,
    setupScrollListener,
    cleanupScrollListener,
  };
}
