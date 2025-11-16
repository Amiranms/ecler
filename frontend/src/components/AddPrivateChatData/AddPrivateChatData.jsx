import styles from "./AddPrivateChatData.module.css";

export default function AddPrivateChatData() {
  return (
    <div className={styles.container}>
      <div className={styles.inputFormContainer}>
        <input
          className={styles.inputForm}
          type="ChatName"
          name="ChatName"
          id="ChatName"
          required
          placeholder="New chat name"
        />
        <button className={styles.createChatButton}> Create!</button>
      </div>
      <div className={styles.chats}>
        <div className={styles.chat}>
          <div className={styles.chatName}> #1 </div>
          <button className={styles.deleteChatButton}>Del</button>
        </div>
        <div className={styles.chat}>
          <div className={styles.chatName}> #2 </div>
          <button className={styles.deleteChatButton}> Del</button>
        </div>
        <div className={styles.chat}>
          <div className={styles.chatName}> #3 </div>
          <button className={styles.deleteChatButton}> Del</button>
        </div>
      </div>
    </div>
  );
}
