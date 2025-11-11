import ReactDom from "react-dom";

const MODAL_STYLES = {
  position: "fixed",
  left: "43%",
  top: "50%",
  backgroundColor: "#FFB",
  padding: "50px",
  zIndex: 1000,
};

const OVERLAY_STYLES = {
  position: "fixed",
  left: 0,
  top: 0,
  right: 0,
  bottom: 0,
  backgroundColor: "rgba(0,0,0,.7)",
  zIndex: 999,
};

export default function Modal({ children, onClose, isOpen = false }) {
  if (!isOpen) {
    return null;
  }
  return ReactDom.createPortal(
    <>
      <div style={MODAL_STYLES} open={isOpen}>
        <button onClick={onClose}>close button</button>
        {children}
      </div>
      <div style={OVERLAY_STYLES}></div>
    </>,
    document.getElementById("modal-portal")
  );
}
