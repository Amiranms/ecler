import styles from "./MessagesArea.module.css";
import TeamMember from "../ChatSideBar/TeamMember";



export default function Message({ children, avatarSrc }) {
  return (
    <div className={styles.userMessageContainer}>
      <div className={styles.avatarContainer}>
        <TeamMember avatarSrc={avatarSrc} />
      </div>
      <div className={styles.messageContainer}>
        <div className={styles.messageText}>{children}</div>
      </div>
    </div>
  );
}
