import styles from "./ChatSideBar.module.css";

export default function ChatEntry({ children }) {
  return <div className={styles.chatEntry}>{children}</div>;
}
