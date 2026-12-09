import { Info } from 'lucide-react'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { StudioKeySelector } from '@/features/studio-key/studio-key-selector'
import { useStudioKey } from '@/features/studio-key/use-studio-key'

import { PlaygroundChat } from './components/chat/playground-chat'
import { PlaygroundInput } from './components/input/playground-input'
import {
  useChatHandler,
  usePlaygroundConversation,
  usePlaygroundOptions,
  usePlaygroundState,
} from './hooks'

export function Playground() {
  const { t } = useTranslation()
  const organizationId = useActiveOrganizationId()
  const studioKey = useStudioKey()
  const {
    config,
    parameterEnabled,
    messages,
    isLoadingMessages,
    models,
    groups,
    updateMessages,
    setModels,
    setGroups,
    updateConfig,
    updateParameterEnabled,
    clearMessages,
  } = usePlaygroundState()

  const { sendChat, stopGeneration, isGenerating } = useChatHandler({
    config,
    parameterEnabled,
    tokenId: studioKey.selectedKeyId,
    onMessageUpdate: updateMessages,
  })

  const {
    editingMessageKey,
    handleSendMessage,
    handleRegenerateMessage,
    handleEditMessage,
    handleEditOpenChange,
    applyEdit,
    handleDeleteMessage,
  } = usePlaygroundConversation({
    messages,
    updateMessages,
    sendChat,
  })

  const handleClearMessages = () => {
    handleEditOpenChange(false)
    clearMessages()
  }

  const { isLoadingModels } = usePlaygroundOptions({
    currentGroup: config.group,
    currentModel: config.model,
    setGroups,
    setModels,
    updateConfig,
  })

  useEffect(() => {
    const keyGroup = studioKey.selectedKey?.group
    if (keyGroup && keyGroup !== 'auto' && config.group !== keyGroup) {
      updateConfig('group', keyGroup)
    }
  }, [config.group, studioKey.selectedKey?.group, updateConfig])

  const selectedKey = studioKey.selectedKey
  let availableGroups = groups
  if (selectedKey?.group && selectedKey.group !== 'auto') {
    availableGroups = groups.filter((group) => group.value === selectedKey.group)
  } else if (selectedKey?.auto_groups?.length) {
    availableGroups = groups.filter((group) =>
      selectedKey.auto_groups?.includes(group.value)
    )
  }

  useEffect(() => {
    if (
      availableGroups.length > 0 &&
      !availableGroups.some((group) => group.value === config.group)
    ) {
      updateConfig('group', availableGroups[0].value)
    }
  }, [availableGroups, config.group, updateConfig])

  return (
    <div className='relative flex size-full min-h-0 flex-col overflow-hidden'>
      {organizationId && (
        <div className='mx-auto w-full max-w-4xl shrink-0 px-4 pt-3'>
          <Alert>
            <Info />
            <AlertDescription>
              {t(
                'Studio requests are billed to the selected API key. Select an organization key to use organization funds.'
              )}
            </AlertDescription>
          </Alert>
        </div>
      )}
      {/* Full-width scroll container: scrolling works even over side whitespace */}
      <div className='flex min-h-0 flex-1 flex-col overflow-hidden'>
        <PlaygroundChat
          messages={messages}
          isLoadingMessages={isLoadingMessages}
          onRegenerateMessage={handleRegenerateMessage}
          onEditMessage={handleEditMessage}
          onDeleteMessage={handleDeleteMessage}
          onSelectPrompt={handleSendMessage}
          isGenerating={isGenerating}
          editingKey={editingMessageKey}
          onCancelEdit={handleEditOpenChange}
          onSaveEdit={(newContent) => applyEdit(newContent, false)}
          onSaveEditAndSubmit={(newContent) => applyEdit(newContent, true)}
        />
      </div>

      {/* Input area: center content and constrain to the same container width */}
      <div className='mx-auto w-full max-w-4xl'>
        <PlaygroundInput
          config={config}
          keySelector={
            <StudioKeySelector
              keys={studioKey.keys}
              selectedKeyId={studioKey.selectedKeyId}
              onChange={studioKey.selectKey}
              isLoading={studioKey.isLoading}
              isError={studioKey.isError}
              onRetry={() => void studioKey.refetch()}
            />
          }
          disabled={isGenerating || !studioKey.selectedKeyId || studioKey.isLoading}
          groups={availableGroups}
          groupValue={config.group}
          isGenerating={isGenerating}
          isModelLoading={isLoadingModels}
          modelValue={config.model}
          models={models}
          parameterEnabled={parameterEnabled}
          onConfigChange={updateConfig}
          onGroupChange={(value) => updateConfig('group', value)}
          onClearMessages={handleClearMessages}
          onModelChange={(value) => updateConfig('model', value)}
          onParameterEnabledChange={updateParameterEnabled}
          onStop={stopGeneration}
          onSubmit={handleSendMessage}
          hasMessages={messages.length > 0}
        />
      </div>
    </div>
  )
}
