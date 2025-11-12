import ReactDom from "react-dom";
import styles from "./Modal.module.css";

const MODAL_STYLES = {
  position: "relative",
  // left: "39%",
  // top: "50%",
  backgroundColor: "rgba(21, 220, 243, 1)",
  // padding: "50px",
  zIndex: 1000,
  height: 400,
  width: 500,
  borderRadius: "8px",
  fontSize: "25px",
  boxShadow: "0 10px 30px rgba(0,0,0,0.6)",
  padding: "30px",
};

const OVERLAY_STYLES = {
  position: "fixed",
  top: 0,
  left: 0,
  width: "100%",
  height: "100%",
  backgroundColor: "rgba(0, 0, 0, 0.5)",
  display: "flex",
  justifyContent: "center",
  alignItems: "center",
  zIndex: 1000,
};

const MODAL_CLOSE_BUTTON_STYLES = {
  position: "absolute",
  bottom: "20px",
  left: "50%",
  transform: "translateX(-50%)",
  border: "none",
  borderRadius: "8px",
  boxShadow: "0 4px 12px rgba(0,0,0,0.3)",
  cursor: "pointer",
  fontSize: "20px",
  fontFamily: "inherit",
};

const MODAL_CONTENT_STYLES = {};

export default function Modal({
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
