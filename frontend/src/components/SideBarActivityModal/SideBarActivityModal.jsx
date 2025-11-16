import ReactDom from "react-dom";
import styles from "./SideBarActivityModal.module.css";


export default function SideBarActivityModal({
  children,
  onClose,
  isOpen = false,
  withCloseButton = true,
}) {
  if (!isOpen) {
    return null;
  }
  return ReactDom.createPortal(
    <>
      <div className={styles.overlay}>
        <div className={styles.modal} open={isOpen}>
          {children}
          {withCloseButton && (
            <button className={styles.closeButton} onClick={onClose}>
              close
            </button>
          )}
        </div>
      </div>
    </>,
    document.getElementById("modal-portal")
  );
}
