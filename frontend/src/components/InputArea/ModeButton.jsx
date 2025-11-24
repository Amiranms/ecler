import styles from "./InputArea.module.css";

export default function ModeButton({ children, avatarUrl }) {
  return (
    <button className={styles.chatModeButton}>
      <img src={avatarUrl} />
      {children}
    </button>
  );
}
