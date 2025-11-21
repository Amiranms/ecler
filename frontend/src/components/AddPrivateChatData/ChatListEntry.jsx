import styles from "./AddPrivateChatData.module.css";

export default function ChatListEntry({ children, delButtonText }) {
  return (
    <div className={styles.chat}>
      <div className={styles.chatName}> {children} </div>
      <button className={styles.deleteChatButton}>{delButtonText}</button>
    </div>
  );
}
